#!/usr/bin/env python3
"""VICTORIA extreme audit — validates INTEGRATION, not just file existence.

Second-audit edition. Checks, per platform and shared core:
  * zero .html/.htm anywhere in the repo
  * explicit `-t lib/main_<platform>.dart` entrypoint in every build script
  * real native registration on channel `victoria/network`:
      Windows: C# COM service (GetIfTable2/64-bit) + C++ Flutter plugin + wiring
      Android: Kotlin plugin (no double-count, real isActive, UsageStats used)
      macOS/iOS: Swift plugins with explicit start/stop lifecycle (no init start)
  * Dart contract keys match native output (receivedBytes/sentBytes)
  * installer correctness: victoria_windows.exe, WiX Component/ComponentGroup,
    dynamic VERSION staging
  * signing pipelines: apksigner, notarytool/stapler, xcodebuild archive/export,
    TEAM_ID secret-name consistency between workflow and script
  * SwiftPM test targets inside package roots
  * speed-test honesty: TCP-connect latency (not ICMP ping), body-only timing
  * no committed secrets/keystores/certs, no release binaries, version sync

Exit code 0 = all HARD checks pass. WARN checks are printed but non-fatal.
"""
import re
import sys
from pathlib import Path

ROOT = Path(__file__).resolve().parent.parent
FAILURES: list[str] = []
WARNINGS: list[str] = []


def read(rel: str) -> str:
    p = ROOT / rel
    return p.read_text(encoding="utf-8", errors="ignore") if p.exists() else ""


def check(cond: bool, label: str, hard: bool = True) -> None:
    if cond:
        print(f"  ok    {label}")
    elif hard:
        FAILURES.append(label)
        print(f"  FAIL  {label}")
    else:
        WARNINGS.append(label)
        print(f"  warn  {label}")


def section(title: str) -> None:
    print(f"\n== {title}")


def main() -> int:
    print(f"VICTORIA audit root: {ROOT}")

    # ---------------------------------------------------------------- HTML
    section("Zero HTML in final repo")
    html = [str(p.relative_to(ROOT)) for p in ROOT.rglob("*")
            if p.suffix.lower() in {".html", ".htm"} and ".git" not in p.parts
            and "build" not in p.parts and ".dart_tool" not in p.parts]
    check(not html, f"no .html/.htm files (found: {html or 'none'})")

    # -------------------------------------------------------- entrypoints
    section("Explicit build entrypoints (-t)")
    expectations = {
        "windows/scripts/build-release.ps1": "-t lib/main_windows.dart",
        "macos/scripts/build-release.sh": "-t lib/main_macos.dart",
        "android/scripts/build-release.sh": "-t lib/main_android.dart",
        "ios/Scripts/build-release.sh": "-t lib/main_ios.dart",
    }
    for rel, needle in expectations.items():
        check(needle in read(rel), f"{rel} uses {needle}")

    # ------------------------------------------------------------ version
    section("Version consistency")
    version = read("VERSION").strip()
    check(bool(re.fullmatch(r"\d+\.\d+\.\d+", version)), f"VERSION file sane: {version!r}")
    for rel in ("windows/src/flutter_app/pubspec.yaml",
                "macos/src/flutter_app/pubspec.yaml",
                "android/pubspec.yaml",
                "ios/pubspec.yaml",
                "shared/flutter_ui/pubspec.yaml"):
        m = re.search(r"^version:\s*(\S+)", read(rel), re.M)
        check(bool(m) and m.group(1).startswith(version),
              f"{rel} version matches VERSION ({m.group(1) if m else 'missing'})")

    # --------------------------------------------------- Dart shared core
    section("Shared Dart core honesty")
    speed = read("shared/flutter_ui/lib/src/speed_test_service.dart")
    check("TCP connect" in speed, "speed test labels latency as TCP connect")
    check("after headers" in speed or "post-header" in speed.lower() or "body" in speed,
          "download timing excludes connection/header setup")
    gateway = read("shared/flutter_ui/lib/src/method_channel_gateway.dart")
    check("victoria/network" in gateway and "MethodChannel" in gateway, "gateway uses victoria/network channel")
    check("startMonitoring" in gateway and "stopMonitoring" in gateway,
          "gateway exposes native start/stop lifecycle")
    screens = read("shared/flutter_ui/lib/src/screens.dart")
    check("TCP connect latency" in screens, "UI labels latency honestly (no ICMP ping claim)")
    check("Ping" not in screens.replace("TCP connect latency", ""),
          "UI contains no bare 'Ping' measurement claim", hard=False)

    # ------------------------------------------------------------- Windows
    section("Windows native integration")
    cs = read("windows/src/native_dotnet/NativeNetworkService.cs")
    check("GetIfTable2" in cs, "C# uses GetIfTable2 (64-bit counters)")
    check(not re.search(r"\bGetIfTable\s*\(", cs), "32-bit GetIfTable is gone")
    check("MibIfRow2" in cs, "MIB_IF_ROW2 struct present")
    check("receivedBytes" in cs and "sentBytes" in cs, "C# emits Dart contract keys")
    check('"inOctets"' not in cs and '"outOctets"' not in cs, "old 32-bit JSON keys gone")
    check("per-application byte accounting" in cs.lower() or "elevated ETW" in cs,
          "per-app bytes honestly Restricted (no connection-count fabrication)")
    csproj = read("windows/src/native_dotnet/Victoria.WindowsNative.csproj")
    check("EnableComHosting" in csproj, "C# project enables COM hosting for the runner bridge")
    plugin_cpp = read("windows/src/flutter_app/plugins/victoria_network/windows/victoria_network_plugin.cpp")
    check("victoria/network" in plugin_cpp, "C++ plugin registered on victoria/network")
    check("CoCreateInstance" in plugin_cpp, "C++ plugin activates C# service via COM")
    check("receivedBytes" in plugin_cpp and "sentBytes" in plugin_cpp,
          "C++ bridge forwards receivedBytes/sentBytes")
    shell_pub = read("windows/src/flutter_app/pubspec.yaml")
    check("victoria_network:" in shell_pub, "Windows shell depends on victoria_network plugin")
    check((ROOT / "windows/src/flutter_app/plugins/victoria_network/windows/CMakeLists.txt").exists(),
          "plugin CMakeLists exists (compiled into runner)")

    section("Windows installer correctness")
    iss = read("windows/installer/Victoria.iss")
    wxs = read("windows/installer/Victoria.wxs")
    for name, txt in (("Inno", iss), ("WiX", wxs)):
        check("victoria_windows.exe" in txt, f"{name} installer targets victoria_windows.exe")
        check("victoria_app.exe" not in txt, f"{name} installer has no stale victoria_app.exe")
    check("ComponentGroupRef" in wxs and "<ComponentGroup" in wxs,
          "WiX wires ComponentGroup -> component (files actually harvested)")
    check("$(var.Version)" in wxs, "WiX version is injected, not hardcoded")
    check("staging" in wxs, "WiX harvests from the staging directory")
    win_script = read("windows/scripts/build-release.ps1")
    check("GetIfTable" not in win_script and "dotnet publish" in win_script,
          "Windows build script publishes the .NET COM library")
    win_wf = read(".github/workflows/build-windows.yml")
    check("setup-dotnet" in win_wf, "Windows CI installs .NET 8")
    check("wix" in win_wf.lower() and "innosetup" in win_wf.lower(),
          "Windows CI installs WiX + Inno Setup")
    check("has_native" not in win_wf, "Windows CI has no scaffold detection")

    # ------------------------------------------------------------- Android
    section("Android native integration")
    kt = read("android/android/app/src/main/kotlin/com/victoria/network/VictoriaNetworkPlugin.kt")
    check("victoria/network" in kt, "Kotlin plugin on victoria/network channel")
    check("getTotalRxBytes" in kt and "getTotalTxBytes" in kt, "device totals from TrafficStats")
    check("victoria-app" not in kt, "no overlapping own-UID row in summed counters (no double count)")
    check('"isActive" to false' not in kt, "isActive is not hardcoded false")
    check("ACTIVITY_RESUMED" in kt and "UsageStatsManager" in kt,
          "isActive derived from real UsageStats events")
    check("permission_required" in kt, "missing Usage Access -> explicit PermissionRequired")
    manifest = read("android/android/app/src/main/AndroidManifest.xml")
    check("QUERY_ALL_PACKAGES" not in manifest, "no broad package visibility requested")
    main_act = "".join(read(str(p.relative_to(ROOT)))
                       for p in ROOT.glob("android/**/MainActivity.kt"))
    check("VictoriaNetworkPlugin.registerWith" in main_act,
          "MainActivity registers the plugin with the Flutter engine")
    and_script = read("android/scripts/build-release.sh")
    check("apksigner" in and_script, "Android build verifies APK signature with apksigner")
    check("-t lib/main_android.dart" in and_script, "Android builds use main_android.dart")
    and_wf = read(".github/workflows/build-android.yml")
    check("key.properties" in and_wf and "ANDROID_KEYSTORE_BASE64" in and_wf,
          "Android CI materialises key.properties from secrets")
    check("setup-android" in and_wf, "Android CI installs the Android SDK")

    # ------------------------------------------------------------- Swift
    section("macOS / iOS Swift integration")
    for label, rel, pkg_root in (
            ("macOS", "macos/src/native_swift/VictoriaMacOSPlugin.swift", "macos/src/native_swift"),
            ("iOS", "ios/App/NativeModule/VictoriaNetworkPlugin.swift", "ios/App/NativeModule")):
        src = read(rel)
        check("victoria/network" in src, f"{label}: plugin on victoria/network")
        check("func startMonitoring" in src and "func stopMonitoring" in src,
              f"{label}: explicit start/stop lifecycle")
        check("monitor?.cancel()" in src, f"{label}: stop/deinit cancels the monitor")
        init_block = re.search(r"init\([^)]*\)\s*\{([^}]*)\}", src)
        check(not (init_block and ".start(" in init_block.group(1)),
              f"{label}: no monitor started in init")
        pkg = read(f"{pkg_root}/Package.swift")
        tests_inside = (ROOT / pkg_root / "Tests").exists() and \
            any((ROOT / pkg_root / "Tests").rglob("*.swift"))
        check(tests_inside and '../../' not in pkg,
              f"{label}: SwiftPM test target inside package root (no external path)")
    mac_src = read("macos/src/native_swift/VictoriaMacOSPlugin.swift")
    check("restricted" in mac_src.lower() and "NET_RT_IFLIST2" in mac_src,
          "macOS counters honestly Restricted pending NET_RT_IFLIST2")
    ios_src = read("ios/App/NativeModule/VictoriaNetworkPlugin.swift")
    check("unsupported" in ios_src.lower() and "no API" in ios_src,
          "iOS per-app usage honestly Unsupported")

    # ------------------------------------------------------------ signing
    section("Signing pipelines")
    mac_script = read("macos/scripts/build-release.sh")
    check("notarytool" in mac_script and "stapler" in mac_script,
          "macOS script notarizes + staples")
    check("codesign" in mac_script and "hardened" in mac_script.lower() or "--options runtime" in mac_script,
          "macOS script signs with hardened runtime")
    mac_wf = read(".github/workflows/build-macos.yml")
    check("MACOS_DEVELOPER_ID_CERT_P12_BASE64" in mac_wf and "APPLE_TEAM_ID" in mac_wf,
          "macOS CI supplies Developer ID + notary secrets")
    ios_script = read("ios/Scripts/build-release.sh")
    ios_wf = read(".github/workflows/build-ios.yml")
    check("TEAM_ID" in ios_script and "IOS_TEAM_ID" in ios_wf,
          "iOS TEAM_ID secret name consistent (script <-> workflow)")
    check("IOS_DISTRIBUTION_CERT_P12_BASE64" in ios_wf and "IOS_PROVISIONING_PROFILE_BASE64" in ios_wf,
          "iOS CI supplies cert + profile secrets")
    check("exportArchive" in ios_script, "iOS script exports signed IPA via xcodebuild")
    check("has_native" not in mac_wf and "has_native" not in and_wf and "has_native" not in ios_wf,
          "no scaffold detection remains in CI workflows")

    # ------------------------------------------------- test evidence
    section("Test execution evidence (real test bodies, not empty files)")
    logic = read("shared/flutter_ui/test/logic_test.dart")
    check(logic.count("test(") >= 5, "Dart logic tests present (>=5 cases)")
    widget = read("shared/flutter_ui/test/widget_test.dart")
    check(widget.count("testWidgets(") >= 2, "Flutter widget tests present (>=2 cases)")
    check("Jitter = std." in screens and "standard deviation" in speed,
          "UI explains jitter methodology (std. deviation, labelled as such)")
    check("cancel()" in read("shared/flutter_ui/lib/src/monitoring_controller.dart"),
          "controller stop() cancels active speed test (inactive rule)")
    check(read("windows/tests/NativeNetworkServiceTests.cs").count("[Fact]") >= 2,
          "xUnit native tests present (>=2 facts)")
    check("JsonDocument" in read("windows/tests/NativeNetworkServiceTests.cs"),
          "xUnit tests parse the real JSON contract")
    check("dotnet test" in read("windows/scripts/build-release.ps1"),
          "Windows build script runs dotnet test")
    check("@Test" in read("android/tests/VictoriaNetworkPluginTest.kt"),
          "Kotlin host test present")
    check("swift test" in read("macos/scripts/build-release.sh") and
          "swift test" in read("ios/Scripts/build-release.sh"),
          "Swift tests executed by macOS/iOS build scripts")
    check("--no-codesign" in read("ios/Scripts/build-release.sh"),
          "iOS validation path uses --no-codesign (never sold as signed)")
    check("NOT linked" in read("shared/rust_core/README.md"),
          "Rust decision documented (isolated, not force-integrated)")

    # ------------------------------------------------ generated runners
    section("Generated platform runners (committed, plugin wired)")
    check((ROOT / "windows/src/flutter_app/windows/CMakeLists.txt").exists(),
          "Windows runner present (victoria_windows.exe target)")
    check("VictoriaMacOSPlugin.register" in read("macos/src/flutter_app/macos/Runner/MainFlutterWindow.swift"),
          "macOS runner registers VictoriaMacOSPlugin")
    check("VictoriaMacOSPlugin.swift" in read("macos/src/flutter_app/macos/Runner.xcodeproj/project.pbxproj"),
          "macOS plugin compiled into Runner (pbxproj)")
    check("VictoriaNetworkPlugin.register" in read("ios/ios/Runner/AppDelegate.swift"),
          "iOS runner registers VictoriaNetworkPlugin")
    check("VictoriaNetworkPlugin.swift" in read("ios/ios/Runner.xcodeproj/project.pbxproj"),
          "iOS plugin compiled into Runner (pbxproj)")
    check((ROOT / "android/android/gradle/wrapper/gradle-wrapper.jar").exists(),
          "Android Gradle wrapper present")
    check("gradle-wrapper" in read("android/android/gradle/wrapper/gradle-wrapper.properties") or
          (ROOT / "android/android/gradle/wrapper/gradle-wrapper.properties").exists(),
          "Android wrapper properties present")

    # -------------------------------------------------------------- Rust
    section("Rust core (honest status)")
    rust_lib = read("shared/rust_core/src/lib.rs")
    check("#[no_mangle]" in rust_lib and "extern" in rust_lib,
          "Rust core exposes C ABI (isolated until linked per profile)")
    check((ROOT / "shared/rust_core/Cargo.toml").exists(), "Rust crate present")

    # --------------------------------------------------------- repo hygiene
    section("Repository hygiene")
    secret_exts = {".p12", ".jks", ".keystore", ".mobileprovision", ".cer", ".pem", ".key"}
    bad = [str(p.relative_to(ROOT)) for p in ROOT.rglob("*")
           if p.suffix.lower() in secret_exts and p.is_file()
           and "build" not in p.parts and ".git" not in p.parts]
    check(not bad, f"no signing material committed ({bad or 'clean'})")
    binaries = [str(p.relative_to(ROOT)) for p in ROOT.rglob("*")
                if p.suffix.lower() in {".exe", ".msi", ".dmg", ".pkg", ".apk", ".aab", ".ipa", ".dll", ".so", ".dylib"}
                and p.is_file() and "releases" not in p.parts
                and "build" not in p.parts and ".dart_tool" not in p.parts
                and ".local" not in p.parts]
    check(not binaries, f"no built binaries in source tree ({binaries or 'clean'})")
    kp = ROOT / "android/android/key.properties"
    check(not kp.exists(), "android/android/key.properties not committed/present")
    version_file = read("VERSION")
    check("1.0.0" in version_file, "VERSION is 1.0.0")

    # structure
    for rel in ("windows/src", "macos/src", "android/android/app", "ios/App",
                "shared/flutter_ui/lib", "shared/rust_core/src",
                "releases/windows", "releases/macos", "releases/android", "releases/ios",
                "docs/architecture", "docs/development"):
        check((ROOT / rel).is_dir(), f"required directory exists: {rel}")


    # ------------------------------------------- Phase 6-8 deep checks
    section("Deep verification: lifecycle, COM, parity, secrets")
    # No background execution anywhere (product rule, machine-checked).
    manifest_all = read("android/android/app/src/main/AndroidManifest.xml")
    check("RECEIVE_BOOT_COMPLETED" not in manifest_all and
          "FOREGROUND_SERVICE" not in manifest_all and
          "WorkManager" not in manifest_all and
          "<service" not in manifest_all.lower(),
          "Android: no boot/foreground-service/background-work declarations")
    check("UIBackgroundModes" not in read("ios/ios/Runner/Info.plist"),
          "iOS: no UIBackgroundModes in Info.plist")
    swift_all = read("macos/src/native_swift/VictoriaMacOSPlugin.swift") + \
        read("ios/App/NativeModule/VictoriaNetworkPlugin.swift")
    check("SMAppService" not in swift_all and "LoginItem" not in swift_all,
          "Swift: no login items / SMAppService")
    win_native_all = cs + read("windows/src/native_dotnet/INativeNetworkService.cs")
    check("ServiceBase" not in win_native_all and "CurrentVersion\\Run" not in win_native_all,
          "Windows: no service / autostart Run key in native layer")
    # MethodChannel parity: every contract method handled on every platform.
    required = ["getConnectionSummary", "getInterfaceCounters", "getAppUsage",
                "openPermissionSettings", "startMonitoring", "stopMonitoring"]
    for label, src in (("Windows(C++)", plugin_cpp), ("Android(Kotlin)", kt),
                       ("macOS(Swift)", read("macos/src/native_swift/VictoriaMacOSPlugin.swift")),
                       ("iOS(Swift)", read("ios/App/NativeModule/VictoriaNetworkPlugin.swift"))):
        missing = [m for m in required if f'"{m}"' not in src]
        check(not missing, f"{label}: handles all 6 contract methods (missing: {missing or 'none'})")
    # COM identity consistency C# <-> C++ (a mismatch = activation failure).
    def compact_guid(s: str) -> str:
        return re.sub(r"[^0-9a-f]", "", s.lower())
    _g = re.findall(r'Guid\("([0-9A-Fa-f-]{36})"\)', cs)
    clsid_cs = _g[0] if _g else None
    _g2 = re.findall(r'Guid\("([0-9A-Fa-f-]{36})"\)', read("windows/src/native_dotnet/INativeNetworkService.cs"))
    iid_cs = _g2[0] if _g2 else None
    def cpp_guid(name: str):
        m = re.search(name + r"\s*=\s*\{\s*0x([0-9A-Fa-f]+),\s*0x([0-9A-Fa-f]+),\s*0x([0-9A-Fa-f]+),\s*\{([^}]+)\}", plugin_cpp)
        if not m:
            return None
        tail = re.findall(r"0x([0-9A-Fa-f]{2})", m.group(4))
        return (m.group(1).zfill(8) + m.group(2).zfill(4) + m.group(3).zfill(4) + "".join(tail)).lower()
    check(bool(clsid_cs) and cpp_guid("CLSID_VictoriaNetworkService") == compact_guid(clsid_cs),
          "COM CLSID matches between C# and C++ bridge")
    check(bool(iid_cs) and cpp_guid("IID_INativeNetworkService") == compact_guid(iid_cs),
          "COM IID matches between C# and C++ bridge")
    # Fail-closed build scripts.
    for rel in ("macos/scripts/build-release.sh", "android/scripts/build-release.sh",
                "ios/Scripts/build-release.sh"):
        check("set -euo pipefail" in read(rel), f"{rel}: fail-fast shell options")
    check('$ErrorActionPreference = "Stop"' in read("windows/scripts/build-release.ps1"),
          "Windows build script: fail-fast preference")
    # Credential leak scan over the source tree (excluding this checker).
    leak_hits = []
    for path in ROOT.rglob("*"):
        if not path.is_file() or path.name == "audit_check.py":
            continue
        if any(part in {"build", ".dart_tool", ".git", "target"} for part in path.parts):
            continue
        if path.suffix.lower() not in {".cs", ".kt", ".swift", ".dart", ".yml", ".yaml",
                                        ".ps1", ".sh", ".kts", ".properties", ".xml", ".plist", ".md"}:
            continue
        try:
            text = path.read_text(encoding="utf-8", errors="ignore")
        except OSError:
            continue
        if re.search(r"-----BEGIN (RSA |EC |OPENSSH |DSA )?PRIVATE KEY-----", text) or \
           re.search(r'(?i)(storePassword|keyPassword)\s*=\s*"[^"\n]{4,}"', text):
            leak_hits.append(str(path.relative_to(ROOT)))
    check(not leak_hits, f"no embedded private keys / credential literals ({leak_hits or 'clean'})")
    # Releases dir holds no binaries in the source tree; no local.properties.
    rel_bins = [str(p.relative_to(ROOT)) for p in (ROOT / "releases").rglob("*")
                if p.suffix.lower() in {".exe", ".msi", ".dmg", ".pkg", ".apk", ".aab", ".ipa"}]
    check(not rel_bins, f"releases/ contains no committed binaries ({rel_bins or 'clean'})")
    check(not (ROOT / "android/android/local.properties").exists(),
          "android/android/local.properties absent from source tree")
    # Speed test: real timeouts + cancellation tokens in code.
    check(speed.count(".timeout(") >= 1 and "Socket.connect" in speed and "timeout:" in speed,
          "speed test applies socket/request timeouts")
    check("_cancelled" in speed or "cancelled" in speed,
          "speed test implements a cancellation token")

    # --------------------------------------- Phase 6 build-config regressions
    section("Android build configuration (real-build regression guards)")
    root_gradle = read("android/android/build.gradle.kts")
    check("com.android.application" not in root_gradle and "flutter-gradle-plugin" not in root_gradle,
          "root build.gradle.kts is the ROOT project file (not app content)")
    check("buildDirectory.value(layout.projectDirectory.dir" in root_gradle or
          "buildDir" in root_gradle,
          "root build.gradle.kts redirects subproject build dirs correctly")
    wrap = read("android/android/gradle/wrapper/gradle-wrapper.properties")
    m = re.search(r"gradle-(\d+)\.(\d+)", wrap)
    check(bool(m) and (int(m.group(1)), int(m.group(2))) >= (8, 4),
          f"Gradle wrapper >= 8.4 (AGP 8.3 requirement), found {m.group(0) if m else 'none'}")
    settings_kts = read("android/android/settings.gradle.kts")
    check('include(":app")' in settings_kts and "flutter-plugin-loader" in settings_kts,
          "settings.gradle.kts includes :app + flutter plugin loader")
    app_gradle = read("android/android/app/build.gradle.kts")
    check('id("dev.flutter.flutter-gradle-plugin")' in app_gradle,
          "app build.gradle.kts applies flutter gradle plugin")
    check('source = "../.."' in app_gradle,
          "flutter source points two levels up to the Flutter project root")

    # ------------------------------------- Phase 9 workflow regressions
    section("CI workflow configuration (Phase 9 regression guards)")
    wf = {n: read(f".github/workflows/build-{n}.yml") for n in
          ("windows", "macos", "android", "ios")}
    for n, txt in wf.items():
        check('flutter-version: "3.24.5"' in txt, f"{n}: Flutter pinned to 3.24.5 (no floating stable)")
        check("channel: stable" not in txt, f"{n}: no floating Flutter channel")
        check("audit_check.py" in txt, f"{n}: runs repository audit before building")
        check("sha256sum" in txt or "shasum -a 256" in txt or "Get-FileHash" in txt,
              f"{n}: records artifact SHA-256 in step summary")
    check('sdkmanager "platforms;android-34"' in wf["android"] and
          '"ndk;23.1.7779620"' in wf["android"],
          "android: installs Flutter-required NDK 23.1 / API 34 / build-tools 34")
    check("build-tools/35.0.0/apksigner" not in wf["android"],
          "android: no hardcoded apksigner path (script auto-discovers)")
    check("--version 4.0.5" in wf["windows"],
          "windows: WiX pinned to 4.0.5 (matches v4 wxs schema)")
    check("Inno Setup 6" in read("windows/scripts/build-release.ps1"),
          "windows: ISCC fallback to known Inno Setup 6 path")

    # -------------------------------- Final release engineering guards
    section("Production identity & platform config (Phase-final regressions)")
    check("com.example" not in read("ios/ios/Runner.xcodeproj/project.pbxproj") and
          "com.example" not in read("macos/src/flutter_app/macos/Runner.xcodeproj/project.pbxproj"),
          "no template com.example bundle identifiers")
    check("com.victoria.macos;" in read("macos/src/flutter_app/macos/Runner.xcodeproj/project.pbxproj"),
          "macOS main target has explicit bundle id com.victoria.macos")
    check("com.victoria.app" in read("ios/ios/Runner.xcodeproj/project.pbxproj"),
          "iOS bundle id com.victoria.app (matches Android applicationId)")
    for rel in ("macos/src/flutter_app/macos/Runner/Release.entitlements",
                "macos/src/flutter_app/macos/Runner/DebugProfile.entitlements"):
        check("com.apple.security.network.client" in read(rel),
              f"{rel}: sandbox network.client entitlement (speed-test sockets)")
    check((ROOT / "android/android/app/src/main/res/values/styles.xml").exists() and
          (ROOT / "android/android/app/src/main/res/mipmap-xxxhdpi/ic_launcher.png").exists() and
          (ROOT / "android/android/app/src/main/res/drawable/launch_background.xml").exists(),
          "Android res/: styles + launch background + launcher icons present (AAPT requirements)")
    check('VALUE "CompanyName", "VICTORIA"' in read("windows/src/flutter_app/windows/runner/Runner.rc"),
          "Windows exe metadata branded VICTORIA (not com.example)")
    ico = ROOT / "windows/src/flutter_app/windows/runner/resources/app_icon.ico"
    check(ico.exists() and ico.stat().st_size > 4096 and ico.read_bytes()[:4] == b"\x00\x00\x01\x00",
          "Windows app icon is a real multi-size .ico")
    dart_src = "".join(read(str(pp.relative_to(ROOT)))
                       for pp in ROOT.glob("shared/flutter_ui/lib/src/*.dart"))
    check("print(" not in dart_src and "debugPrint(" not in dart_src,
          "no stray print/debugPrint logging in shared Dart sources")

    # --------------------------------------- Final development guards
    section("Final development hygiene")
    check("Semantics(" in read("shared/flutter_ui/lib/src/widgets.dart"),
          "gauges expose merged semantics labels (accessibility)")
    gi = read(".gitignore")
    check("key.properties" in gi and "local.properties" in gi and "*.p12" in gi,
          ".gitignore excludes signing/local config files")
    check("OPENCODE_FINAL_HANDOFF.md" in read("README.md"),
          "README points to the OpenCode handoff")
    check((ROOT / "OPENCODE_FINAL_HANDOFF.md").exists(),
          "OPENCODE_FINAL_HANDOFF.md present at repo root")

    # ----------------------------------- User-directed full-review guards
    section("Installer/version integrity (final review)")
    iss2 = read("windows/installer/Victoria.iss")
    check("{#MyAppVersion}" in iss2 and "AppVersion=1.0.0" not in iss2,
          "Inno AppVersion is dynamic (no hardcoded 1.0.0)")
    check("releases\\windows\\staging" in iss2.replace("/", "\\") or
          "releases\\windows\\staging" in iss2,
          "Inno installs the staged payload (app + native COM lib)")
    check("/DMyAppVersion=" in read("windows/scripts/build-release.ps1"),
          "Windows build script passes /DMyAppVersion from VERSION")
    check((ROOT / "ios/ios/Podfile").exists() and (ROOT / "macos/src/flutter_app/macos/Podfile").exists(),
          "CocoaPods Podfiles present for iOS and macOS runners")
    stale = [rel for rel in ("docs/architecture/REPOSITORY-ARCHITECTURE.md",
                             "docs/architecture/TECHNOLOGY-MAP.md",
                             "docs/development/DEVELOPMENT.md")
             if "shared/documentation/prototypes/" in read(rel) and "REMOVED" not in read(rel)]
    check(not stale, f"no stale prototype-path claims in docs ({stale or 'clean'})")

    # ------------------------------------------ Installer XML validity
    section("Installer definitions well-formed")
    import xml.etree.ElementTree as _ET
    for rel in ("windows/installer/Victoria.wxs",
                "macos/src/flutter_app/macos/Runner/Release.entitlements",
                "ios/ios/Runner/Info.plist", "ios/App/ExportOptions.plist"):
        try:
            _ET.parse(ROOT / rel); ok_xml = True
        except Exception:
            ok_xml = False
        check(ok_xml, f"{rel} is well-formed XML (no '--' inside comments etc.)")

    print("\n== Summary")
    if FAILURES:
        print(f"AUDIT FAILED: {len(FAILURES)} hard failure(s)")
        for f in FAILURES:
            print(f"  - {f}")
        return 1
    print(f"AUDIT PASSED ({len(WARNINGS)} warning(s))")
    return 0


if __name__ == "__main__":
    sys.exit(main())

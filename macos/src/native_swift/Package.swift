// swift-tools-version:5.9
import PackageDescription

// Pure-core package: the Flutter plugin file (VictoriaMacOSPlugin.swift)
// is compiled by the Flutter macOS runner, not by SwiftPM, because it
// imports FlutterMacOS. Tests live at Tests/VictoriaMacOSNativeCoreTests
// INSIDE the package root (a path outside the root is rejected by SwiftPM).
let package = Package(
    name: "VictoriaMacOSNativeCore",
    platforms: [.macOS(.v13)],
    products: [
        .library(name: "VictoriaMacOSNativeCore", targets: ["VictoriaMacOSNativeCore"])
    ],
    targets: [
        .target(
            name: "VictoriaMacOSNativeCore",
            path: ".",
            sources: ["VictoriaInterfaces.swift"]
        ),
        .testTarget(
            name: "VictoriaMacOSNativeCoreTests",
            dependencies: ["VictoriaMacOSNativeCore"]
        ),
    ]
)

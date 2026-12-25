# windows/src/flutter_app — Dart shell (Windows)

Flutter Windows app shell: Dart entrypoint `main_windows.dart` importing
`shared/flutter_ui`, plus the Flutter-generated Windows runner (C++).
Hand-written C++ is limited to the thin COM bridge to the C# library in
`../native_dotnet/`; all authored logic lives in Dart or C#.

Status: source implemented; platform build/signing pending (see AUDIT-REPORT).

# ios/App

iOS host project (generated Xcode project) and the authored Swift native
module in `NativeModule/` (**Swift, iOS SDK**). The Dart entrypoint lives in
`../lib/`; shared UI in `../../shared/flutter_ui/`.

Signing/provisioning via CI secrets only — never commit certificates.
**Status: source implemented; platform build/signing pending (see AUDIT-REPORT).
`../../docs/architecture/TECHNOLOGY-MAP.md` §7.

import XCTest
import VictoriaMacOSNativeCore

final class VictoriaMacOSPluginTests: XCTestCase {
    func testInterfaceNamesReturnsRealInterfaces() {
        let names = VictoriaInterfaces.names()
        // lo0 must exist on every macOS system.
        XCTAssertTrue(names.contains("lo0"), "expected lo0 in \(names)")
    }
}

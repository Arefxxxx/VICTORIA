import XCTest
import VictoriaNativeCore

final class VictoriaNetworkPluginTests: XCTestCase {
    func testInterfaceNamesNonEmpty() {
        XCTAssertFalse(VictoriaInterfaces.names().isEmpty)
    }
}

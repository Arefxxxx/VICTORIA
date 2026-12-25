import Foundation

/// Pure macOS interface enumeration (no Flutter dependency — unit-testable
/// with SwiftPM/XCTest on macOS).
public enum VictoriaInterfaces {
    /// Real interface names via getifaddrs(3), e.g. ["en0", "lo0"].
    public static func names() -> [String] {
        var addrs: UnsafeMutablePointer<addrinfo>?
        guard getifaddrs(&addrs) == 0, let first = addrs else { return [] }
        defer { freeifaddrs(addrs) }
        var names = Set<String>()
        var cursor: UnsafeMutablePointer<addrinfo>? = first
        while let node = cursor {
            if let namePtr = node.pointee.ai_name {
                names.insert(String(cString: namePtr))
            }
            cursor = node.pointee.ai_next
        }
        return names.sorted()
    }
}

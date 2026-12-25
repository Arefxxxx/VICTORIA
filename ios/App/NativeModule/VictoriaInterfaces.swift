import Foundation

/// Pure iOS interface enumeration (no Flutter dependency — unit-testable).
public enum VictoriaInterfaces {
    /// Real interface names via getifaddrs(3), e.g. ["en0", "pdp_ip0", "lo0"].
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

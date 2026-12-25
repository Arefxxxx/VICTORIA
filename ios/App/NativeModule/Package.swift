// swift-tools-version:5.9
import PackageDescription

// Pure-core package (see macos/src/native_swift/Package.swift for rationale).
// Tests live at Tests/VictoriaNativeCoreTests INSIDE the package root.
let package = Package(
    name: "VictoriaNativeCore",
    platforms: [.iOS(.v15)],
    products: [
        .library(name: "VictoriaNativeCore", targets: ["VictoriaNativeCore"])
    ],
    targets: [
        .target(
            name: "VictoriaNativeCore",
            path: ".",
            sources: ["VictoriaInterfaces.swift"]
        ),
        .testTarget(
            name: "VictoriaNativeCoreTests",
            dependencies: ["VictoriaNativeCore"]
        ),
    ]
)

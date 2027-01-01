// Runs a hook when the screen is locked or unlocked and when the Varmilo VA100
// is connected or disconnected:
//
//   hw-va100-events /path/to/hook
//   hook <locked|unlocked|connected|disconnected> <locked|unlocked>
//
// The second argument is the state of the screen right now.
import CoreGraphics
import Foundation
import IOKit.hid

guard CommandLine.arguments.count == 2 else {
    FileHandle.standardError.write(Data("usage: hw-va100-events /path/to/hook\n".utf8))
    exit(64)
}
let hook = URL(fileURLWithPath: CommandLine.arguments[1])
let hooks = DispatchQueue(label: "hooks")
let clock = ISO8601DateFormatter()
setvbuf(stdout, nil, _IOLBF, 0)

let session = CGSessionCopyCurrentDictionary() as? [String: Any]
var screen = session?["CGSSessionScreenIsLocked"] as? Bool ?? false ? "locked" : "unlocked"

func emit(_ event: String) {
    let state = screen
    hooks.async {
        let process = Process()
        process.executableURL = hook
        process.arguments = [event, state]
        do {
            try process.run()
            process.waitUntilExit()
            print(clock.string(from: Date()), event, state, "hook exit", process.terminationStatus)
        } catch {
            print(clock.string(from: Date()), event, state, "hook failed:", error.localizedDescription)
        }
    }
}

// Apple does not document these notification names.
for (name, state) in [("com.apple.screenIsLocked", "locked"), ("com.apple.screenIsUnlocked", "unlocked")] {
    DistributedNotificationCenter.default().addObserver(
        forName: Notification.Name(name), object: nil, queue: .main
    ) { _ in
        screen = state
        emit(state)
    }
}

let manager = IOHIDManagerCreate(kCFAllocatorDefault, 0)
IOHIDManagerSetDeviceMatching(manager, [
    kIOHIDVendorIDKey: 0x19F5, kIOHIDProductIDKey: 0x3303,
    kIOHIDDeviceUsagePageKey: 0xFF60, kIOHIDDeviceUsageKey: 0x61,
] as CFDictionary)
IOHIDManagerRegisterDeviceMatchingCallback(manager, { _, _, _, _ in emit("connected") }, nil)
IOHIDManagerRegisterDeviceRemovalCallback(manager, { _, _, _, _ in emit("disconnected") }, nil)
IOHIDManagerScheduleWithRunLoop(manager, CFRunLoopGetMain(), CFRunLoopMode.defaultMode.rawValue)

print(clock.string(from: Date()), "started, screen", screen)
RunLoop.main.run()

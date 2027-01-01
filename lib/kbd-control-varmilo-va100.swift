import CoreGraphics
import Foundation
import IOKit.hid

struct Light {
  var brightness: UInt8?
  var effect: UInt8?

  func matches(_ target: Light) -> Bool {
    guard let brightness, let wanted = target.brightness else { return false }
    return effect == target.effect && abs(Int(brightness) - Int(wanted)) <= brightnessTolerance
  }
}

let brightnessTolerance = 2

let lockedLight = Light(brightness: 178, effect: 5)
let unlockedLight = Light(brightness: 254, effect: 38)

let matching: [String: Any] = [
  "VendorID": 0x19F5, "ProductID": 0x3303,
  "DeviceUsagePage": 0xFF60, "DeviceUsage": 0x61,
]

let session = CGSessionCopyCurrentDictionary() as? [String: Any]
var locked = session?["CGSSessionScreenIsLocked"] as? Bool ?? false
var keyboard: IOHIDDevice?
var confirmed = Light()
var generation = 0
let buffer = UnsafeMutablePointer<UInt8>.allocate(capacity: 64)
let clock = ISO8601DateFormatter()

func log(_ message: String) {
  print(clock.string(from: Date()), message)
}

func send(_ device: IOHIDDevice, _ command: [UInt8]) -> IOReturn {
  let report = command + [UInt8](repeating: 0, count: 32 - command.count)
  return IOHIDDeviceSetReport(device, kIOHIDReportTypeOutput, 0, report, report.count)
}

func apply(_ reason: String) {
  generation += 1
  attempt(reason, generation, triesLeft: 5)
}

func attempt(_ reason: String, _ current: Int, triesLeft: Int) {
  guard current == generation else { return }
  let light = locked ? lockedLight : unlockedLight
  let summary = "effect \(light.effect!), brightness \(light.brightness!)"
  guard let device = keyboard else { return log("\(reason): no keyboard on cable") }
  guard triesLeft > 0 else { return log("\(reason): \(summary) not confirmed") }

  confirmed = Light()
  let commands: [[UInt8]] = [
    [0x07, 3, 1, light.brightness!], [0x07, 3, 2, light.effect!],
    [0x08, 3, 1], [0x08, 3, 2],
  ]
  for command in commands {
    let result = send(device, command)
    if result != kIOReturnSuccess {
      log("\(reason): send failed 0x\(String(UInt32(bitPattern: result), radix: 16))")
    }
  }
  DispatchQueue.main.asyncAfter(deadline: .now() + 0.5) {
    guard current == generation else { return }
    if confirmed.matches(light) {
      return log("\(reason): \(summary), reads \(confirmed.brightness!)")
    }
    attempt(reason, current, triesLeft: triesLeft - 1)
  }
}

let manager = IOHIDManagerCreate(kCFAllocatorDefault, IOOptionBits(kIOHIDOptionsTypeNone))
IOHIDManagerSetDeviceMatching(manager, matching as CFDictionary)
IOHIDManagerRegisterDeviceMatchingCallback(manager, { _, _, _, device in
  keyboard = device
  IOHIDDeviceRegisterInputReportCallback(device, buffer, 64, { _, _, _, _, _, report, length in
    guard length > 3, report[0] == 0x08, report[1] == 3 else { return }
    if report[2] == 1 { confirmed.brightness = report[3] }
    if report[2] == 2 { confirmed.effect = report[3] }
  }, nil)
  apply("keyboard connected")
}, nil)
IOHIDManagerRegisterDeviceRemovalCallback(manager, { _, _, _, device in
  if keyboard == device { keyboard = nil }
  log("keyboard disconnected")
}, nil)
IOHIDManagerScheduleWithRunLoop(manager, CFRunLoopGetMain(), CFRunLoopMode.defaultMode.rawValue)

setvbuf(stdout, nil, _IOLBF, 0)
log("started, screen locked: \(locked)")

let opened = IOHIDManagerOpen(manager, IOOptionBits(kIOHIDOptionsTypeNone))
if opened != kIOReturnSuccess {
  log("HID open failed 0x\(String(UInt32(bitPattern: opened), radix: 16))")
}

for (name, state) in [("com.apple.screenIsLocked", true), ("com.apple.screenIsUnlocked", false)] {
  DistributedNotificationCenter.default().addObserver(
    forName: Notification.Name(name), object: nil, queue: .main
  ) { _ in
    locked = state
    apply(state ? "locked" : "unlocked")
  }
}

RunLoop.main.run()

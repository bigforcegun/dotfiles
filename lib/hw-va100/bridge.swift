// USB bridge for the Varmilo VA100. The only program that talks to the keyboard.
//
//   check                         can single keys be painted? (exit code)
//   get                           print the current effect and brightness
//   set [effect N] [brightness N] change them and verify by reading back
//   stream                        read frames of 105 RGB triples from stdin
//
// Exit codes: 0 ok, 1 no keyboard, 2 cannot open, 3 stock firmware,
// 4 disconnected, 5 not confirmed, 6 busy, 64 usage.
import Foundation
import IOKit.hid

let productName = "V-VA100"
let ledCount = 105, ledsPerPacket = 9, packetSize = 32
let brightnessTolerance = 2

enum Status: Int32 {
    case ok = 0, noKeyboard, cannotOpen, stockFirmware, disconnected, notConfirmed, busy
    case usage = 64
}

func finish(_ status: Status, _ message: String) -> Never {
    FileHandle.standardError.write(Data("hw-va100-bridge: \(message)\n".utf8))
    exit(status.rawValue)
}

// MARK: one owner at a time

let lockPath = NSTemporaryDirectory() + "hw-va100-bridge.lock"
let lock = open(lockPath, O_CREAT | O_RDWR, 0o600)

/// The process id in the file is only trusted while somebody holds the lock.
func takeLock(interrupting: Bool) {
    guard lock >= 0 else { finish(.busy, "cannot create \(lockPath)") }
    let deadline = Date().addingTimeInterval(4)
    while flock(lock, LOCK_EX | LOCK_NB) != 0 {
        guard interrupting, Date() < deadline else { finish(.busy, "another program is using the keyboard") }
        var text = [UInt8](repeating: 0, count: 16)
        let n = pread(lock, &text, 15, 0)
        if n > 0, let owner = pid_t(String(decoding: text[0..<n], as: UTF8.self)), owner > 1 { kill(owner, SIGTERM) }
        usleep(100_000)
    }
    ftruncate(lock, 0)
    let me = Array(String(getpid()).utf8)
    pwrite(lock, me, me.count, 0)
}

// MARK: keyboard

final class Keyboard {
    private let manager = IOHIDManagerCreate(kCFAllocatorDefault, 0)
    private let device: IOHIDDevice
    private let input = UnsafeMutablePointer<UInt8>.allocate(capacity: 64)
    private var replies: [[UInt8]] = []

    init() {
        IOHIDManagerSetDeviceMatching(manager, [
            kIOHIDVendorIDKey: 0x19F5, kIOHIDProductIDKey: 0x3303,
            kIOHIDDeviceUsagePageKey: 0xFF60, kIOHIDDeviceUsageKey: 0x61,
        ] as CFDictionary)
        let found = (IOHIDManagerCopyDevices(manager) as? Set<IOHIDDevice>) ?? []
        guard let device = found.first(where: {
            IOHIDDeviceGetProperty($0, kIOHIDProductKey as CFString) as? String == productName
        }) else { finish(.noKeyboard, "no \(productName) on USB") }
        self.device = device
        guard IOHIDDeviceOpen(device, 0) == kIOReturnSuccess else { finish(.cannotOpen, "cannot open the keyboard") }
        let me = Unmanaged.passUnretained(self).toOpaque()
        IOHIDDeviceRegisterInputReportCallback(device, input, 64, { context, _, _, _, _, report, length in
            Unmanaged<Keyboard>.fromOpaque(context!).takeUnretainedValue()
                .replies.append(Array(UnsafeBufferPointer(start: report, count: length)))
        }, me)
        IOHIDDeviceScheduleWithRunLoop(device, CFRunLoopGetCurrent(), CFRunLoopMode.defaultMode.rawValue)
    }

    func send(_ command: [UInt8]) {
        var packet = command + [UInt8](repeating: 0, count: packetSize - command.count)
        guard IOHIDDeviceSetReport(device, kIOHIDReportTypeOutput, 0, &packet, packetSize) == kIOReturnSuccess
        else { finish(.disconnected, "keyboard disconnected") }
    }

    /// Reply that starts with `echo`, or nil if the firmware rejects the command or stays silent.
    func ask(_ command: [UInt8], echo: Int = 1) -> [UInt8]? {
        replies = []
        send(command)
        let deadline = Date().addingTimeInterval(0.5)
        while Date() < deadline {
            CFRunLoopRunInMode(.defaultMode, 0.02, true)
            for reply in replies where reply.count >= 4 {
                if reply.starts(with: command.prefix(echo)) { return reply }
                if reply[0] == 0xFF { return nil }
            }
            replies = []
        }
        return nil
    }

    var canPaint: Bool { (0..<2).contains { _ in ask([0x27])?[1] == UInt8(ledCount) } }
    func light(_ parameter: UInt8) -> Int? { ask([0x08, 3, parameter], echo: 3).map { Int($0[3]) } }
    func setLight(_ parameter: UInt8, _ value: UInt8) { _ = ask([0x07, 3, parameter, value], echo: 3) }
    func paintingMode(_ on: Bool) -> Bool { ask([on ? 0x25 : 0x26])?[1] == 1 }

    func paint(_ frame: [UInt8]) {
        for start in stride(from: 0, to: ledCount, by: ledsPerPacket) {
            let end = min(start + ledsPerPacket, ledCount)
            let moreFollows: UInt8 = end < ledCount ? 0x80 : 0
            send([0x24, UInt8(start), UInt8(end - start) | moreFollows] + frame[(start * 3)..<(end * 3)])
        }
    }
}

let brightnessParameter: UInt8 = 1, effectParameter: UInt8 = 2

// MARK: commands

func check() {
    guard Keyboard().canPaint else { finish(.stockFirmware, "stock firmware, single keys cannot be painted") }
}

func get() {
    let keyboard = Keyboard()
    guard let effect = keyboard.light(effectParameter), let brightness = keyboard.light(brightnessParameter)
    else { finish(.notConfirmed, "the keyboard did not answer") }
    print("effect \(effect)\nbrightness \(brightness)")
}

func set(_ arguments: [String]) {
    var wanted: [(parameter: UInt8, value: UInt8)] = []
    for i in stride(from: 0, to: arguments.count, by: 2) {
        let names = ["effect": effectParameter, "brightness": brightnessParameter]
        guard i + 1 < arguments.count, let parameter = names[arguments[i]], let value = UInt8(arguments[i + 1])
        else { usage() }
        wanted.append((parameter, value))
    }
    guard !wanted.isEmpty else { usage() }
    takeLock(interrupting: true)
    let keyboard = Keyboard()
    if keyboard.canPaint { _ = keyboard.paintingMode(false) }
    for attempt in 0..<5 {
        if attempt > 0 { usleep(300_000) }
        for w in wanted { keyboard.setLight(w.parameter, w.value) }
        let confirmed = wanted.allSatisfy { w in
            guard let now = keyboard.light(w.parameter) else { return false }
            return abs(now - Int(w.value)) <= (w.parameter == brightnessParameter ? brightnessTolerance : 0)
        }
        if confirmed { return }
    }
    finish(.notConfirmed, "the keyboard did not confirm the change")
}

var interrupted: sig_atomic_t = 0

func stream() {
    takeLock(interrupting: false)
    signal(SIGINT, SIG_IGN)
    // No SA_RESTART: SIGTERM has to break the blocking read below.
    var action = sigaction()
    action.__sigaction_u.__sa_handler = { _ in interrupted = 1 }
    sigaction(SIGTERM, &action, nil)

    let keyboard = Keyboard()
    guard keyboard.canPaint else { finish(.stockFirmware, "stock firmware, single keys cannot be painted") }
    guard keyboard.paintingMode(true) else { finish(.notConfirmed, "painting mode was not confirmed") }
    usleep(200_000)

    let size = ledCount * 3
    var frame = [UInt8](repeating: 0, count: size)
    frames: while true {
        var got = 0
        while got < size {
            let n = frame.withUnsafeMutableBytes { read(0, $0.baseAddress! + got, size - got) }
            if n <= 0 || interrupted != 0 { break frames }
            got += n
        }
        keyboard.paint(frame)
    }
    guard keyboard.paintingMode(false) else { finish(.notConfirmed, "the normal effect was not restored") }
    if interrupted != 0 { finish(.busy, "interrupted by another command") }
}

func usage() -> Never {
    finish(.usage, "usage: check | get | set [effect N] [brightness N] | stream")
}

let arguments = Array(CommandLine.arguments.dropFirst())
switch arguments.first {
case "check" where arguments.count == 1: check()
case "get" where arguments.count == 1: get()
case "set": set(Array(arguments.dropFirst()))
case "stream" where arguments.count == 1: stream()
default: usage()
}

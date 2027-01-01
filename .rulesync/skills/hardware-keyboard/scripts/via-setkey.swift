import Foundation
import IOKit.hid
let mgr = IOHIDManagerCreate(kCFAllocatorDefault, 0)
IOHIDManagerSetDeviceMatching(mgr, ["VendorID":0x19F5,"ProductID":0x3303,"DeviceUsagePage":0xFF60,"DeviceUsage":0x61] as CFDictionary)
guard let dev = (IOHIDManagerCopyDevices(mgr) as? Set<IOHIDDevice>)?.first else { print("device not found"); exit(1) }
let r = IOHIDDeviceOpen(dev, 0)
guard r == kIOReturnSuccess else { print("open failed", String(UInt32(bitPattern:r), radix:16)); exit(2) }
var last: [UInt8]? = nil
let buf = UnsafeMutablePointer<UInt8>.allocate(capacity: 64)
IOHIDDeviceRegisterInputReportCallback(dev, buf, 64, { _,_,_,_,_,rep,len in last = Array(UnsafeBufferPointer(start: rep, count: len)) }, nil)
IOHIDDeviceScheduleWithRunLoop(dev, CFRunLoopGetCurrent(), CFRunLoopMode.defaultMode.rawValue)
func req(_ c:[UInt8]) -> [UInt8]? {
  var p = c + [UInt8](repeating:0, count:32-c.count); last = nil
  let s = IOHIDDeviceSetReport(dev, kIOHIDReportTypeOutput, 0, &p, 32)
  if s != kIOReturnSuccess { print("send failed", String(UInt32(bitPattern:s), radix:16)); return nil }
  let end = Date().addingTimeInterval(1)
  while Date() < end { CFRunLoopRunInMode(.defaultMode, 0.02, true); if let l = last { if l[0]==c[0] { return l }; if l[0]==0xFF { return nil }; last = nil } }
  return nil
}
func hex(_ a:[UInt8]?) -> String { a?.map{String(format:"%02x",$0)}.joined(separator:" ") ?? "no reply" }

let old = [UInt8](try! Data(contentsOf: URL(fileURLWithPath:"/tmp/via-probe/keymap-backup.bin")))
guard let b = req([0x04,0,0,20]) else { print("read failed"); exit(3) }
print("F13 key before:", hex(Array(b[4...5])))
guard b[4]==0, b[5]==0x68 else { print("unexpected keycode, not writing"); exit(4) }
_ = req([0x05,0,0,20,0x78,0x21])
print("F13 key after:", hex(req([0x04,0,0,20]).map{Array($0[4...5])}))
var now:[UInt8]=[]
while now.count < old.count { let n=min(28,old.count-now.count), o=now.count
  guard let x = req([0x12,UInt8(o>>8),UInt8(o&255),UInt8(n)]) else { print("verify read failed"); exit(5) }
  now += x[4..<(4+n)] }
for i in stride(from:0,to:old.count,by:2) where old[i] != now[i] || old[i+1] != now[i+1] { let p=i/2; print("changed: layer \(p/126) row \(p%126/21) col \(p%21):", hex([old[i],old[i+1]]), "->", hex([now[i],now[i+1]])) }

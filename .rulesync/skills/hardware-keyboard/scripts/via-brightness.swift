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

guard let b = req([0x08,3,1]) else { print("read failed"); exit(3) }
let orig = b[3]; print("before:", orig)
_ = req([0x07,3,1,40]); print("after set 40:", req([0x08,3,1])?[3] ?? 0)
Thread.sleep(forTimeInterval: 1.5)
_ = req([0x07,3,1,orig]); let back = req([0x08,3,1])?[3] ?? 0
print("restored:", back, back == orig ? "OK" : "MISMATCH")

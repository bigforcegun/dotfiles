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
print("protocol:", hex(req([0x01]).map{Array($0[1...2])}))
print("macros:", hex(req([0x0C]).map{Array($0[1...1])}), "macro buffer:", hex(req([0x0D]).map{Array($0[1...2])}))
for (n,i) in [("brightness",1),("effect",2),("speed",3),("color",4)] { print("light \(n):", hex(req([0x08,3,UInt8(i)]).map{Array($0[3...4])})) }
guard let lc = req([0x11]) else { print("layer count: no reply"); exit(3) }
let layers = Int(lc[1]); print("layers:", layers)
let total = layers*6*21*2; var out:[UInt8] = []
while out.count < total { let n = min(28,total-out.count), o = out.count
  guard let x = req([0x12,UInt8(o>>8),UInt8(o&255),UInt8(n)]) else { print("keymap read failed at", o); exit(4) }
  out += x[4..<(4+n)] }
func kc(_ l:Int,_ r:Int,_ c:Int)->String { let i=(l*126+r*21+c)*2; return String(format:"0x%04x",Int(out[i])<<8|Int(out[i+1])) }
for l in 0..<layers { print("layer \(l): topright(0,20)=\(kc(l,0,20)) bottom:", [0,1,2,6,9,10,11,13].map{kc(l,5,$0)}.joined(separator:" ")) }
try! Data(out).write(to: URL(fileURLWithPath:"/tmp/via-probe/keymap-backup.bin")); print("backup bytes:", out.count)

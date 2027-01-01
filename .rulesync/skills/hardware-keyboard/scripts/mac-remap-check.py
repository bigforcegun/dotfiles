import sys,plistlib,subprocess
n={0x700000039:"Caps",0x7000000E0:"LCtrl",0x7000000E2:"LOpt",0x7000000E3:"LCmd",0x7000000E4:"RCtrl",0x7000000E6:"ROpt",0x7000000E7:"RCmd",0xFF00000003:"Fn",0xFF0100000003:"Fn(FF01)"}
def show(v): return ", ".join(sorted(n.get(int(p["HIDKeyboardModifierMappingSrc"]),"?")+"->"+n.get(int(p["HIDKeyboardModifierMappingDst"]),"?") for p in v or [])) or "EMPTY"
d=plistlib.loads(subprocess.check_output(["defaults","-currentHost","export","-g","-"]))
print("saved:",show(d.get("com.apple.keyboard.modifiermapping.6645-12870-0")))
def walk(x):
    if isinstance(x,list):
        for i in x: yield from walk(i)
    elif isinstance(x,dict):
        yield x; yield from walk(x.get("IORegistryEntryChildren",[]))
for x in walk(plistlib.loads(subprocess.check_output(["ioreg","-c","AppleUserHIDEventService","-r","-l","-w0","-a"]))):
    if x.get("ProductID")==12870 and "HIDEventServiceProperties" in x:
        print("live:",x.get("Product"),x.get("Transport"),hex(x["IORegistryEntryID"]),show(x["HIDEventServiceProperties"].get("HIDKeyboardModifierMappingPairs")))

// Opens one app the way Finder does, and prints one line of JSON: when its window showed, when its content was
// drawn, and how much memory all its processes used. Then it quits the app. run.sh builds and calls it.
//
// Usage: measure <name> <path of the .app> [arguments for the app]
// APP_HOME, when set, is the home folder that the app sees, so that it can use a profile of its own.

import Cocoa
import Darwin

let watchSeconds = 15.0  // how long the window is watched
let memorySeconds = 20.0  // when memory is read, counted from the launch
let columns = 320, rows = 200, block = 20  // the size that captures are shrunk to, and the blocks they are cut in
let tolerance = 12  // how far a grey value (0 to 255) may be off and still be the same

func fail(_ message: String) -> Never {
  FileHandle.standardError.write(Data((message + "\n").utf8))
  exit(1)
}

/// Finds a system function that Swift does not offer.
func systemFunction<T>(_ name: String, as type: T.Type) -> T {
  guard let symbol = dlsym(UnsafeMutableRawPointer(bitPattern: -2), name) else { fail("macOS has no \(name) here") }
  return unsafeBitCast(symbol, to: type)
}

// The app that macOS holds responsible for a process. A system webview runs in processes that are not children of the
// app that shows it, so without this most of Wayfare's memory would be missed.
let responsibleApp = systemFunction(
  "responsibility_get_pid_responsible_for_pid", as: (@convention(c) (pid_t) -> pid_t).self)
// Captures one window, even when another covers it.
let captureWindow = systemFunction(
  "CGWindowListCreateImage", as: (@convention(c) (CGRect, UInt32, UInt32, UInt32) -> Unmanaged<CGImage>?).self)

let arguments = CommandLine.arguments
guard arguments.count >= 3, let bundle = Bundle(path: arguments[2]), let bundleID = bundle.bundleIdentifier else {
  fail("usage: measure <name> <path of the .app> [arguments for the app]")
}
guard CGPreflightScreenCaptureAccess() else {
  fail("Allow Screen Recording for this terminal in System Settings → Privacy & Security, then start it again.")
}

func now() -> Double { Double(DispatchTime.now().uptimeNanoseconds) / 1e9 }
func wait(_ seconds: Double) { RunLoop.current.run(until: Date(timeIntervalSinceNow: seconds)) }
func runningCopies() -> [NSRunningApplication] {
  NSRunningApplication.runningApplications(withBundleIdentifier: bundleID).filter { !$0.isTerminated }
}

/// The largest normal window of the app that is on screen.
func mainWindow(of app: pid_t) -> CGWindowID? {
  let options: CGWindowListOption = [.optionOnScreenOnly, .excludeDesktopElements]
  let windows = CGWindowListCopyWindowInfo(options, kCGNullWindowID) as? [[String: Any]] ?? []
  var largest: (id: CGWindowID, area: CGFloat)?
  for window in windows {
    guard window[kCGWindowOwnerPID as String] as? pid_t == app,
      window[kCGWindowLayer as String] as? Int == 0,
      window[kCGWindowAlpha as String] as? Double ?? 1 > 0,
      let id = window[kCGWindowNumber as String] as? CGWindowID,
      let bounds = window[kCGWindowBounds as String] as? NSDictionary,
      let frame = CGRect(dictionaryRepresentation: bounds),
      frame.width >= 400, frame.height >= 300
    else { continue }
    let area = frame.width * frame.height
    if area > largest?.area ?? 0 { largest = (id, area) }
  }
  return largest?.id
}

/// A capture as a small grey picture, so that hundreds of them can be kept and compared.
func shrink(_ image: CGImage) -> [UInt8] {
  var pixels = [UInt8](repeating: 0, count: columns * rows)
  pixels.withUnsafeMutableBytes { buffer in
    let context = CGContext(
      data: buffer.baseAddress, width: columns, height: rows, bitsPerComponent: 8, bytesPerRow: columns,
      space: CGColorSpaceCreateDeviceGray(), bitmapInfo: 0)!
    context.interpolationQuality = .low
    context.draw(image, in: CGRect(x: 0, y: 0, width: columns, height: rows))
  }
  return pixels
}

func same(_ a: UInt8, _ b: UInt8) -> Bool { abs(Int(a) - Int(b)) <= tolerance }

/// The pixels that hold content: text, icons and lines. They are the ones that differ from the middle value of the
/// block around them. A plain comparison of whole pictures would not do: an empty dark window is already more than 90%
/// the same as a finished dark screen.
func contentPixels(of picture: [UInt8]) -> [Int] {
  var content: [Int] = []
  for top in stride(from: 0, to: rows, by: block) {
    for left in stride(from: 0, to: columns, by: block) {
      let places = (top..<top + block).flatMap { y in (left..<left + block).map { x in y * columns + x } }
      let middle = places.map { picture[$0] }.sorted()[places.count / 2]
      content += places.filter { !same(picture[$0], middle) }
    }
  }
  return content
}

guard runningCopies().isEmpty else { fail("\(arguments[1]) is already open. Quit it first.") }

// Launch, and watch the window.
var app: pid_t = 0
let launch = now()
let configuration = NSWorkspace.OpenConfiguration()
configuration.activates = true
configuration.arguments = Array(arguments.dropFirst(3))
if let home = ProcessInfo.processInfo.environment["APP_HOME"] { configuration.environment = ["HOME": home] }
NSWorkspace.shared.openApplication(at: bundle.bundleURL, configuration: configuration) { opened, error in
  if let error { fail("Could not open \(arguments[1]): \(error.localizedDescription)") }
  if let opened { app = opened.processIdentifier }
}
var windowShown: Double?
var pictures: [(time: Double, pixels: [UInt8])] = []
while now() - launch < watchSeconds {
  if app == 0 { app = runningCopies().first?.processIdentifier ?? 0 }
  guard app != 0, let window = mainWindow(of: app) else {
    wait(0.004)
    continue
  }
  let time = now() - launch
  if windowShown == nil { windowShown = time }
  // 8: the window alone. 17: without its shadow (1), one pixel for each point (16).
  if let image = captureWindow(.null, 8, window, 17)?.takeRetainedValue() { pictures.append((time, shrink(image))) }
  wait(time < 6 ? 0.008 : 0.05)
}
guard let windowShown, let final = pictures.last?.pixels else { fail("\(arguments[1]) showed no window") }

/// When this share of the content was in its final place, and stayed there.
let content = contentPixels(of: final)
func drawn(_ share: Double) -> Double {
  var since = pictures.last!.time
  for picture in pictures.reversed() {
    let ready = content.filter { same(picture.pixels[$0], final[$0]) }.count
    if Double(ready) < share * Double(content.count) { break }
    since = picture.time
  }
  return since
}

// Read the memory of every process of the app.
while now() - launch < memorySeconds { wait(0.1) }
var processes = [pid_t](repeating: 0, count: 8192)
processes = Array(processes[0..<Int(proc_listallpids(&processes, Int32(processes.count * MemoryLayout<pid_t>.size)))])
var parents: [pid_t: pid_t] = [:]
for process in processes {
  var info = proc_bsdshortinfo()
  if proc_pidinfo(process, PROC_PIDT_SHORTBSDINFO, 0, &info, Int32(MemoryLayout.size(ofValue: info))) > 0 {
    parents[process] = pid_t(info.pbsi_ppid)
  }
}
func descendsFromApp(_ process: pid_t) -> Bool {
  var current = process
  while current > 1 {
    if current == app { return true }
    current = parents[current] ?? 0
  }
  return false
}
func rounded(_ value: Double, to places: Double) -> NSDecimalNumber {
  NSDecimalNumber(string: String(format: "%.\(Int(places))f", value))
}
var total = 0.0
var memory: [[String: Any]] = []
for process in processes where process > 1 && (responsibleApp(process) == app || descendsFromApp(process)) {
  var name = [CChar](repeating: 0, count: 256)
  proc_name(process, &name, UInt32(name.count))
  var usage = rusage_info_v4()
  let status = withUnsafeMutablePointer(to: &usage) {
    $0.withMemoryRebound(to: rusage_info_t?.self, capacity: 1) { proc_pid_rusage(process, RUSAGE_INFO_V4, $0) }
  }
  // Leaving one out would make the total too low.
  guard status == 0 else { fail("Could not read the memory of \(String(cString: name))") }
  let megabytes = Double(usage.ri_phys_footprint) / 1_048_576
  total += megabytes
  memory.append(["name": String(cString: name), "mb": rounded(megabytes, to: 1)])
}

let result: [String: Any] = [
  "app": arguments[1],
  "version": bundle.infoDictionary?["CFBundleShortVersionString"] as? String ?? "",
  "windowSeconds": rounded(windowShown, to: 3),
  "contentSeconds": rounded(drawn(0.9), to: 3),
  "content99Seconds": rounded(drawn(0.99), to: 3),
  "memoryMB": rounded(total, to: 1),
  "processes": memory,
]
print(String(data: try! JSONSerialization.data(withJSONObject: result, options: [.sortedKeys]), encoding: .utf8)!)

runningCopies().forEach { $0.terminate() }
let asked = now()
while !runningCopies().isEmpty {
  if now() - asked > 15 { fail("\(arguments[1]) did not quit. It may be asking about unsaved work.") }
  wait(0.2)
}

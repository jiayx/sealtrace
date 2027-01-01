// A process can be alive while iOS still shows its empty launch screen.
// Check that the form's teal banner and burgundy booklet have both rendered.
import CoreGraphics
import Foundation
import ImageIO

let file = URL(fileURLWithPath: CommandLine.arguments[1])
guard let source = CGImageSourceCreateWithURL(file as CFURL, nil),
      let image = CGImageSourceCreateImageAtIndex(source, 0, nil) else { exit(1) }
let w = 160, h = 320
let ctx = CGContext(data: nil, width: w, height: h, bitsPerComponent: 8, bytesPerRow: w * 4,
                    space: CGColorSpace(name: CGColorSpace.sRGB)!,
                    bitmapInfo: CGImageAlphaInfo.premultipliedLast.rawValue)!
ctx.draw(image, in: CGRect(x: 0, y: 0, width: w, height: h))
let data = ctx.data!.bindMemory(to: UInt8.self, capacity: w * h * 4)
var green = 0, red = 0
for i in stride(from: 0, to: w * h * 4, by: 4) {
    let r = data[i], g = data[i + 1], b = data[i + 2]
    if r < 55 && g > 65 && g < 140 && b > 50 && b < 135 { green += 1 }
    if r > 132 && r < 210 && g < 90 && b > 40 && b < 105 { red += 1 }
}
print("Header and booklet pixels: \(green), \(red)")
if green < 2200 || red < 180 { exit(1) }

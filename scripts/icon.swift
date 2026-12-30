// swift scripts/icon.swift (macOS). Same passport mark as Android and the NSH header.
import CoreGraphics
import ImageIO
import Foundation

let rgb = CGColorSpaceCreateDeviceRGB()
let ctx = CGContext(data: nil, width: 1024, height: 1024, bitsPerComponent: 8,
                    bytesPerRow: 0, space: rgb, bitmapInfo: CGImageAlphaInfo.noneSkipLast.rawValue)!
let ink = CGColor(red: 7/255, green: 92/255, blue: 80/255, alpha: 1)
let gold = CGColor(red: 241/255, green: 228/255, blue: 189/255, alpha: 1)
ctx.translateBy(x: 0, y: 1024)
ctx.scaleBy(x: 1024/108, y: -1024/108)
ctx.setFillColor(ink)
ctx.fill(CGRect(x: 0, y: 0, width: 108, height: 108))
ctx.setFillColor(gold)
ctx.addPath(CGPath(roundedRect: CGRect(x: 28, y: 20, width: 52, height: 68), cornerWidth: 8, cornerHeight: 8, transform: nil))
ctx.fillPath()
ctx.setStrokeColor(ink)
ctx.setLineWidth(3)
ctx.move(to: CGPoint(x: 36, y: 20))
ctx.addLine(to: CGPoint(x: 36, y: 88))
ctx.move(to: CGPoint(x: 44, y: 46))
ctx.addLine(to: CGPoint(x: 72, y: 46))
ctx.move(to: CGPoint(x: 46, y: 73))
ctx.addLine(to: CGPoint(x: 70, y: 73))
ctx.strokePath()
ctx.strokeEllipse(in: CGRect(x: 44, y: 32, width: 28, height: 28))
ctx.strokeEllipse(in: CGRect(x: 51, y: 32, width: 14, height: 28))
ctx.addEllipse(in: CGRect(x: 53, y: 68, width: 10, height: 10))
ctx.drawPath(using: .fillStroke)
let path = URL(fileURLWithPath: "ios/Assets.xcassets/AppIcon.appiconset/AppIcon.png")
let sink = CGImageDestinationCreateWithURL(path as CFURL, "public.png" as CFString, 1, nil)!
CGImageDestinationAddImage(sink, ctx.makeImage()!, nil)
precondition(CGImageDestinationFinalize(sink))

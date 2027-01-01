// Run from the root with swift scripts/icon.swift. The same chip mark appears
// in the title bar, the iOS icon and the masked Android launcher.
import AppKit
import ImageIO

struct Mark: Decodable {
    let size, glyphSize, stroke: Double
    let background, gold, path: String
}
let mark = try JSONDecoder().decode(Mark.self, from: Data(contentsOf: URL(fileURLWithPath: "icon/mark.json")))
func render(_ name: String, _ size: Double, _ opaque: Bool) {
    let inset = (size - mark.glyphSize) / 2
    let background = opaque ? mark.background : "none"
    let svg = """
    <svg xmlns="http://www.w3.org/2000/svg" width="1024" height="1024" viewBox="0 0 \(size) \(size)">
      <rect width="100%" height="100%" fill="\(background)"/>
      <path transform="translate(\(inset) \(inset))" d="\(mark.path)" fill="none" stroke="\(mark.gold)"
            stroke-width="\(mark.stroke)" stroke-linecap="round" stroke-linejoin="round"/>
    </svg>
    """
    let image = NSImage(data: Data(svg.utf8))!
    let alpha: CGImageAlphaInfo = opaque ? .noneSkipLast : .premultipliedLast
    let context = CGContext(data: nil, width: 1024, height: 1024, bitsPerComponent: 8, bytesPerRow: 0,
                            space: CGColorSpace(name: CGColorSpace.sRGB)!, bitmapInfo: alpha.rawValue)!
    NSGraphicsContext.saveGraphicsState()
    NSGraphicsContext.current = NSGraphicsContext(cgContext: context, flipped: false)
    image.draw(in: NSRect(x: 0, y: 0, width: 1024, height: 1024))
    NSGraphicsContext.restoreGraphicsState()
    let file = URL(fileURLWithPath: "icon/\(name).png")
    let sink = CGImageDestinationCreateWithURL(file as CFURL, "public.png" as CFString, 1, nil)!
    CGImageDestinationAddImage(sink, context.makeImage()!, nil)
    precondition(CGImageDestinationFinalize(sink))
}
render("icon", mark.size, true)
render("foreground", mark.size * 108 / 72, false)

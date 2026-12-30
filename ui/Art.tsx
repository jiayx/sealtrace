import { Canvas, Path2D, type CanvasRenderingContext2D as Context } from "nsh";

export const color = {
  paper: "#F5F7F4", ink: "#162F2D", muted: "#556B67", teal: "#07695B", mint: "#DDF1E9",
  line: "#D8E1DC", white: "#FFFFFF", gold: "#F2DFA5", red: "#AC332F", amber: "#885018",
};
const circle = Math.PI * 2;

function rounded(c: Context, x: number, y: number, w: number, h: number, r: number, fill: string) {
  const p = new Path2D();
  p.roundRect(x, y, w, h, r);
  c.fillStyle = fill;
  c.fill(p);
}

const paths = {
  help: "M9 9a3 3 0 1 1 4.5 2.6Q12 12.4 12 14M12 17h.01M22 12a10 10 0 1 1-20 0a10 10 0 1 1 20 0",
  chip: "M3 6Q3 4 5 4H19Q21 4 21 6V18Q21 20 19 20H5Q3 20 3 18ZM3 12H8M16 12H21M16 12a4 4 0 1 1-8 0a4 4 0 1 1 8 0",
  lock: "M5 12Q5 10 7 10H17Q19 10 19 12V19Q19 21 17 21H7Q5 21 5 19ZM8 10V7a4 4 0 0 1 8 0V10M12 14V17",
  nfc: "M5 9Q8 12 5 15M9 6Q15 12 9 18M13 3Q22 12 13 21M2 12H2.1",
  close: "M6 6L18 18M18 6L6 18",
  back: "M15 5L8 12L15 19",
  next: "M9 5L16 12L9 19",
  list: "M8 3H17L21 7V19Q21 21 19 21H8Q6 21 6 19V5Q6 3 8 3ZM10 9H16M10 13H17M10 17H14",
  ok: "M4 12L10 18L20 6",
  alert: "M12 4V14M12 19H12.1",
  reload: "M20 11A8 8 0 1 0 18 17M20 4V11H13",
  shield: "M12 2L20 5V11Q20 18 12 22Q4 18 4 11V5ZM8.5 11.5L11 14L15.5 9.5",
};

export function Icon(props: { name: keyof typeof paths; size?: number; tint?: string }) {
  const side = props.size ?? 20;
  return <Canvas style={{ width: side, height: side, flexShrink: 0 }}
    draw={(c) => {
      c.scale(side / 24, side / 24);
      c.lineWidth = 1.85;
      c.lineJoin = c.lineCap = "round";
      c.strokeStyle = props.tint ?? color.teal;
      c.stroke(new Path2D(paths[props.name]));
    }} />;
}

// Curved security lines, the booklet and a ticket are drawn at device scale.
export function Cover() {
  return <Canvas style={{ position: "absolute", left: 0, right: 0, top: 0, bottom: 0 }}
    draw={(c, { width: w, height: h }) => {
      c.scale(w / 350, h / 156);
      c.strokeStyle = "#33776B";
      c.lineWidth = 0.55;
      for (let i = 0; i < 21; i++) {
        c.beginPath();
        c.moveTo(-5, 121 + i * 2.6);
        c.bezierCurveTo(140, 215 - i * 1.7, 173, 37 + i * 2.2, 364, 136 - i * 8);
        c.stroke();
      }
      c.save();
      c.translate(309, 79);
      c.rotate(0.32);
      rounded(c, -26, -52, 53, 103, 5, "#F5EFDB");
      rounded(c, -26, -52, 53, 16, 5, "#D6BC86");
      c.fillStyle = "#D6BC86";
      c.fillRect(-26, -44, 53, 8);
      c.fillStyle = "#8EA39D";
      for (let i = 0; i < 3; i++) c.fillRect(-18, -27 + i * 6, i === 2 ? 21 : 37, 2);
      for (let i = 0; i < 14; i++) c.fillRect(-17 + i * 2.7, 26, i % 3 === 0 ? 1.9 : 0.9, 14);
      c.restore();
      c.save();
      c.translate(268, 78);
      c.rotate(-0.19);
      rounded(c, -41, -52, 82, 109, 7, "#164D45");
      rounded(c, -42, -55, 82, 109, 7, "#F5E8C6");
      rounded(c, -43, -57, 82, 109, 7, "#8A2937");
      rounded(c, -43, -57, 79, 107, 7, "#A93847");
      c.fillStyle = "#842636";
      c.fillRect(-36, -56, 1.6, 105);
      c.strokeStyle = color.gold;
      c.lineWidth = 1.45;
      c.beginPath();
      c.arc(0, -9, 19, 0, circle);
      c.stroke();
      c.beginPath();
      c.ellipse(0, -9, 9, 19, 0, 0, circle);
      c.stroke();
      c.stroke(new Path2D("M-19 -9H19M-16 -19Q0 -14 16 -19M-16 1Q0 -4 16 1M0 -28V10"));
      c.fillStyle = color.gold;
      c.font = "bold 8px sans-serif";
      c.textAlign = "center";
      c.fillText("PASSPORT", 0, 26);
      c.stroke(new Path2D("M-8 32H8V42H-8ZM-8 37H-3M3 37H8M3 37a3 3 0 1 1-6 0a3 3 0 1 1 6 0"));
      c.restore();
    }} />;
}

export function ScanArt() {
  return <Canvas style={{ width: 220, height: 212, alignSelf: "center" }} draw={(c) => {
    for (const [r, fill] of [[103, "#EBF3ED"], [85, "#DBEDE4"], [65, "#C6E3D6"]] as const) {
      c.fillStyle = fill;
      c.beginPath();
      c.arc(110, 106, r, 0, circle);
      c.fill();
    }
    c.save();
    c.translate(94, 110);
    c.rotate(-0.19);
    rounded(c, -38, -51, 76, 104, 7, "#9F3746");
    c.strokeStyle = color.gold;
    c.lineWidth = 2;
    c.stroke(new Path2D("M17 0A17 17 0 1 1-17 0A17 17 0 1 1 17 0M-17 0H17M0 -17C-12 -10 -12 10 0 17C12 10 12 -10 0 -17M-11 32H11"));
    c.restore();
    c.translate(133, 101);
    c.rotate(0.15);
    rounded(c, -29, -56, 58, 112, 10, color.ink);
    rounded(c, -25, -52, 50, 104, 7, "#F9FCF9");
    rounded(c, -10, -48, 20, 4, 2, color.ink);
    c.strokeStyle = color.teal;
    c.lineCap = "round";
    c.lineWidth = 2.7;
    c.stroke(new Path2D("M-8 -4Q-4 0 -8 4M-2 -9Q7 0 -2 9M4 -14Q18 0 4 14"));
  }} />;
}

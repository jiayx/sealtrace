import { host, Keyboard, signal } from "nsh";
import { BackHandler } from "nsh/mobile";

export type Source = {
  url: string; state: string; number?: string; issued?: string; next?: string; entries: number;
};

export type Report = {
  verdict: "revoked" | "notListed" | "unknown" | "sources";
  checkedAt: string; reason?: string; selected?: string; serial?: string; protocol?: string;
  revokedAt?: string; expires?: string; sources: Source[];
};

// A missing, mismatched or future host response must never become a
// "not listed" result by falling through the view's display logic.
function parseReport(json: string, onlyLists: boolean): Report {
  const report = JSON.parse(json) as Report;
  if (!Array.isArray(report.sources) || !report.sources.every((s) =>
    typeof s.url === "string" && typeof s.state === "string")) throw new Error("invalid sources");
  if (report.verdict === "unknown") return report;
  if (typeof report.selected !== "string" || !report.selected || !report.sources.some((s) =>
    s.state === "verified" && s.number === report.selected)) throw new Error("missing verified list");
  if (onlyLists) {
    if (report.verdict !== "sources" || report.serial) throw new Error("unexpected passport result");
  } else if ((report.verdict !== "revoked" && report.verdict !== "notListed") ||
             typeof report.serial !== "string" || !/^[0-9A-F]+$/.test(report.serial)) {
    throw new Error("invalid certificate result");
  }
  return report;
}

type Screen = "form" | "help" | "scanning" | "loading" | "failure" | "report" | "sources";

export function validDate(s: string) {
  if (!/^[0-9]{6}$/.test(s)) return false;
  const year = Number(s.slice(0, 2)), month = Number(s.slice(2, 4)), day = Number(s.slice(4));
  const days = [31, year % 4 === 0 ? 29 : 28, 31, 30, 31, 30, 31, 31, 30, 31, 30, 31];
  return month >= 1 && month <= 12 && day > 0 && day <= days[month - 1];
}

export const errorText: Record<string, [string, string]> = {
  busy: ["读卡器正在使用", "请先关闭其他正在使用 NFC 的应用，再重新扫描。"],
  unsupported: ["无法使用 NFC", "请使用支持 NFC 的真机。iPhone 还需要带 NFC 权限的签名。"],
  disabled: ["NFC 未开启", "请在手机系统设置中打开 NFC，再返回扫描。"],
  invalidInput: ["请核对护照信息", "请按护照资料页上的号码、出生日期和有效期填写。"],
  notPassport: ["未识别到护照芯片", "请移开银行卡等其他感应卡，确认使用的是带芯片标志的电子护照。"],
  accessDenied: ["无法建立安全连接", "核对护照号码和两个日期，尤其注意字母 O 和数字 0。部分芯片使用的访问协议可能暂不受支持。"],
  interrupted: ["扫描中断", "取下厚手机壳，把手机贴紧护照。感应到芯片后请保持不动，直到读取完成。"],
  timeout: ["扫描超时", "尝试把手机背面从封面缓慢移动到资料页或封底，感应到芯片后保持不动。"],
  invalidSod: ["无法读取签发证书", "芯片中的签名文件缺失或格式不受支持，无法判断吊销状态。"],
  untrusted: ["签名未能验证", "仅支持中国内地护照签发机构。芯片签名、证书链或签发机构未能通过验证，无法判断是否吊销。"],
  trustError: ["证书库不可用", "本地信任证书未能验证，请更新应用后重试。"],
  host: ["无法启动读卡器", "请在签迹的 iOS 或 Android 应用中使用 NFC 扫描。"],
};

export const reasonText: Record<string, string> = {
  noList: "没有可用的已验签清单。请检查网络、系统日期和下方的来源状态。",
  conflict: "两个来源的已签名清单存在冲突，请稍后刷新。",
  issuer: "清单签发机构与芯片证书的签发机构不匹配。",
  validity: "签发证书不在有效期内，清单可能已不再包含该证书。",
  authorityRevoked: "清单包含上级签发机构证书的吊销记录，无法确认签发证书状态。",
  predates: "最新可用清单发布时，这张证书还未生效。",
  trustError: "本地信任证书未能验证，请更新应用后重试。",
  untrusted: "未能确认签发证书，请重新扫描。",
  internal: "未取得可核对的清单，请检查网络后重试。",
};

export function createFlow() {
  const screen = signal<Screen>("form");
  const number = signal(""), birth = signal(""), expiry = signal("");
  const warning = signal(""), stage = signal("waiting"), failure = signal("host");
  const report = signal<Report | null>(null);
  const listOnly = signal(false);
  // Ignore a late response after cancellation, backgrounding, or another scan.
  let epoch = 0;
  const clearInput = () => {
    number.set(""); birth.set(""); expiry.set(""); warning.set("");
  };
  const home = (erase = false) => {
    Keyboard.dismiss();
    epoch++;
    host.post("cancel");
    if (erase) clearInput();
    screen.set("form");
    report.set(null);
    warning.set("");
  };
  const back = () => {
    if (screen() === "form") return false;
    home();
    return true;
  };
  BackHandler.on("press", back);
  host.on("clear", () => home(true));
  host.on<string>("progress", (step) => {
    if (screen() === "scanning") stage.set(step);
  });

  async function lookup(onlyLists: boolean) {
    const id = ++epoch;
    Keyboard.dismiss();
    listOnly.set(onlyLists);
    screen.set("loading");
    let result: Report;
    try {
      const json = await host.call<string>(onlyLists ? "sources" : "check", null, { timeout: 20000 });
      result = parseReport(json, onlyLists);
    } catch {
      result = { verdict: "unknown", checkedAt: "", reason: "internal", sources: [] };
    }
    if (id !== epoch) return;
    report.set(result);
    screen.set(onlyLists ? "sources" : "report");
  }

  async function scan() {
    if (screen() !== "form") return;
    const doc = number().trim().toUpperCase();
    if (!/^[A-Z0-9]{9}$/.test(doc)) { warning.set("护照号码需填写 9 位字母或数字。"); return; }
    if (!validDate(birth())) { warning.set("请检查出生日期，按年月日填写 6 位数字。"); return; }
    if (!validDate(expiry())) { warning.set("请检查有效期，按年月日填写 6 位数字。"); return; }
    Keyboard.dismiss();
    const id = ++epoch;
    warning.set("");
    stage.set("waiting");
    screen.set("scanning");
    let code: string;
    try {
      code = await host.call<string>("scan", { number: doc, birth: birth(), expiry: expiry() }, { timeout: 75000 });
    } catch (err) {
      code = (err as { code?: string }).code === "ETIMEDOUT" ? "timeout" : "host";
    }
    if (id !== epoch) return;
    if (code === "ready") {
      clearInput();
      await lookup(false);
    } else if (code === "cancelled") {
      home();
    } else {
      host.post("cancel");
      failure.set(errorText[code] ? code : "host");
      screen.set("failure");
    }
  }

  return { screen, number, birth, expiry, warning, stage, failure, report, listOnly, home, back, lookup, scan,
    help: () => { Keyboard.dismiss(); screen.set("help"); },
    clearInput, ios: host.params.platform === "ios" };
}

export type Flow = ReturnType<typeof createFlow>;

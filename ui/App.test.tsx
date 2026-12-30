import { expect, open, test, type App } from "nsh/test";
import { validDate, type Report } from "./flow";

const list = {
  url: "https://pkddownload1.icao.int/CRLs/CHN_CHN.crl", number: "13834", state: "verified",
  issued: "2026-11-29T16:06:37Z", next: "2027-02-27T16:06:37Z", entries: 60,
};
const data: Report = {
  verdict: "notListed", selected: list.number, serial: "01020304", checkedAt: "2026-12-30T01:23:00Z",
  protocol: "PACE", sources: [list, { ...list, url: "https://pkddownload2.icao.int/CRLs/CHN.crl" }],
};

async function fill(app: App, birth = "900508") {
  await app.type("id:number", "e12345678");
  await app.type("id:birth", birth);
  await app.type("id:expiry", "320321");
}

test("validates the two MRZ dates including leap years", () => {
  expect(validDate("000229")).toBe(true);
  for (const value of ["12345", "001300", "230229", "991132", "120431", "20aa01"]) {
    expect(validDate(value)).toBe(false);
  }
});

test("incomplete info never starts NFC", async () => {
  const app = await open("./App.tsx");
  await app.press("开始 NFC 扫描");
  expect(app.shows("护照号码需填写 9 位字母或数字。")).toBe(true);
  await fill(app, "950229");
  await app.press("开始 NFC 扫描");
  expect(app.shows("请检查出生日期，按年月日填写 6 位数字。")).toBe(true);
  expect(app.host.calls()).toEqual([]);
  await app.press("清空");
  expect(app.value("id:number")).toBe("");
});

test("help preserves input, a background event clears it", async () => {
  const app = await open("./App.tsx", { host: { params: { platform: "ios" } } });
  await fill(app);
  await app.press("使用说明");
  expect(app.shows("贴近芯片")).toBe(true);
  await app.press("id:back");
  expect(app.value("id:birth")).toBe("900508");
  await app.host.send("clear", null);
  expect(app.value("id:birth")).toBe("");
  expect(app.value("id:expiry")).toBe("");
});

test("a completed scan only sends credentials to the NFC handler, and clears them", async () => {
  const app = await open("./App.tsx", { host: { handlers: {
    scan: () => "ready", check: () => JSON.stringify(data),
  } } });
  await fill(app);
  await app.press("开始 NFC 扫描");
  expect(app.shows("未列入吊销清单")).toBe(true);
  expect(app.shows(data.serial!)).toBe(true);
  expect(app.host.calls()).toEqual([
    { name: "scan", data: { number: "E12345678", birth: "900508", expiry: "320321" } },
    { name: "check", data: null },
  ]);
  expect(app.requests()).toEqual([]);
  await app.press("完成并清除");
  expect(app.value("id:number")).toBe("");
  expect(app.shows(data.serial!)).toBe(false);
});

test("a failed lookup can be retried without another NFC scan", async () => {
  let calls = 0;
  const app = await open("./App.tsx", { host: { handlers: {
    scan: () => "ready",
    check: () => JSON.stringify(++calls === 1 ? { ...data, verdict: "unknown", reason: "noList", sources: [] } :
      { ...data, verdict: "revoked", revokedAt: "2026-11-29T14:27:54Z" }),
  } } });
  await fill(app);
  await app.press("开始 NFC 扫描");
  expect(app.shows("无法判断吊销状态")).toBe(true);
  expect(app.shows("未列入吊销清单")).toBe(false);
  await app.press("重新查询");
  expect(app.shows("签发证书已吊销")).toBe(true);
  expect(app.shows("吊销时间 2026-11-29 14:27 UTC")).toBe(true);
  expect(app.host.calls().filter((c) => c.name === "scan").length).toBe(1);
});

test("cancelled scans never resurrect results", async () => {
  let finish: (code: string) => void = () => {};
  const app = await open("./App.tsx", { host: { handlers: {
    scan: () => new Promise<string>((resolve) => { finish = resolve; }),
  } } });
  await fill(app);
  await app.press("开始 NFC 扫描");
  await app.host.send("progress", "reading");
  expect(app.shows("正在读取签发证书")).toBe(true);
  await app.press("取消扫描");
  finish("ready");
  await app.wait(20);
  expect(app.shows("开始 NFC 扫描")).toBe(true);
  expect(app.host.calls().some((c) => c.name === "check")).toBe(false);
});

test("unrecognized, incomplete or mismatched replies never show a certificate verdict", async () => {
  const responses = [
    { ...data, verdict: "new-status" },
    { ...data, verdict: "sources" },
    { ...data, serial: undefined },
    { ...data, selected: "123" },
    { ...data, sources: [{ ...list, state: "expired" }] },
  ];
  let response = 0;
  const app = await open("./App.tsx", { host: { handlers: {
    scan: () => "ready", check: () => JSON.stringify(responses[response++]),
  } } });
  await fill(app);
  for (let i = 0; i < responses.length; i++) {
    await app.press(i === 0 ? "开始 NFC 扫描" : "重新查询");
    expect(app.shows("无法判断吊销状态")).toBe(true);
    expect(app.shows("未列入吊销清单")).toBe(false);
    expect(app.shows("签发证书已吊销")).toBe(false);
  }
  expect(response).toBe(responses.length);
});

test("unsupported device offers a safe explanation and editing", async () => {
  const app = await open("./App.tsx", { host: { handlers: { scan: () => "unsupported" } } });
  await fill(app);
  await app.press("开始 NFC 扫描");
  expect(app.shows("无法使用 NFC")).toBe(true);
  await app.press("返回核对信息");
  expect(app.value("id:expiry")).toBe("320321");
});

test("public list inspection does not pretend to have checked a passport", async () => {
  const app = await open("./App.tsx", { host: { handlers: {
    sources: () => JSON.stringify({ ...data, serial: undefined, verdict: "sources" }),
  } } });
  await app.press("id:sources");
  expect(app.shows("清单可用")).toBe(true);
  expect(app.shows("CHN.crl")).toBe(true);
  expect(app.shows("CHN_CHN.crl")).toBe(true);
  expect(app.shows("未列入吊销清单")).toBe(false);
  expect(app.host.calls()).toEqual([{ name: "sources", data: null }]);
});

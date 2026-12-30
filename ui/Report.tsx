import { Text, View } from "nsh";
import { color, Icon } from "./Art";
import { Action, Header, Scope, copy, heading, note, panel, row } from "./Controls";
import { reasonText, type Flow, type Source } from "./flow";

const sourceStates: Record<string, string> = {
  verified: "验签通过", invalid: "格式不支持", badSignature: "验签失败",
  expired: "已过期", future: "尚未生效", unavailable: "下载失败",
};

function date(value?: string) {
  return value ? value.slice(0, 16).replace("T", " ") : "—";
}

function Detail(props: { label: string; value: string }) {
  return <View style={{ ...row, alignItems: "flex-start" }}>
    <Text style={note}>{props.label}</Text>
    <Text style={{ ...note, flex: 1, color: color.ink, textAlign: "right", fontWeight: "600" }}>{props.value}</Text>
  </View>;
}

function Listing(props: { item: Source; index: number }) {
  const { item, index } = props;
  const verified = item.state === "verified";
  return <View style={{ ...panel, gap: 10 }}>
    <View style={{ ...row, justifyContent: "space-between" }}>
      <Text style={{ ...heading, fontSize: 15 }}>{index === 0 ? "CHN_CHN.crl" : "CHN.crl"}</Text>
      <View style={{ ...row, gap: 4 }}>
        <Icon name={verified ? "ok" : "alert"} size={15} tint={verified ? color.teal : color.amber} />
        <Text style={{ fontSize: 13, color: verified ? color.teal : color.amber }}>{sourceStates[item.state] ?? "状态未知"}</Text>
      </View>
    </View>
    <Text style={note}>{item.url.replace("https://", "")}</Text>
    {item.number ? <View style={{ gap: 6, borderTopWidth: 1, borderColor: color.line, paddingTop: 10 }}>
      <Detail label="清单编号" value={item.number} />
      <Detail label="吊销记录" value={item.entries + " 条"} />
      <Detail label="发布时间" value={date(item.issued)} />
      <Detail label="下次更新" value={date(item.next)} />
    </View> : null}
  </View>;
}

export function ReportPage(props: { flow: Flow }) {
  const flow = props.flow;
  const r = flow.report()!;
  const lists = flow.listOnly();
  const revoked = r.verdict === "revoked", unknown = r.verdict === "unknown";
  const accent = revoked ? color.red : unknown ? color.amber : color.teal;
  const headline = unknown ? (lists ? "暂无可用清单" : "无法判断吊销状态") :
    lists ? "清单可用" : revoked ? "签发证书已吊销" : "未列入吊销清单";
  const message = unknown ? reasonText[r.reason ?? ""] ?? reasonText.internal :
    lists ? "这里展示的是公开的证书吊销清单，尚未查询任何护照。" :
    revoked ? "签发证书的序列号与清单中的一条记录一致。请联系签发机关了解影响。" :
    "在本次采用的清单中，未找到这张签发证书的序列号。";
  return <View style={{ gap: 16 }}>
    <Header title={lists ? "吊销清单" : "证书核对结果"} back={flow.back} />
    <View style={{ ...panel, backgroundColor: revoked ? "#FBE6E4" : unknown ? "#FBEED7" : color.mint }}>
      <View style={row}>
        <View style={{ width: 29, height: 29, backgroundColor: accent, borderRadius: 15, alignItems: "center", justifyContent: "center" }}>
          <Icon name={revoked || unknown ? "alert" : "ok"} tint={color.white} size={21} />
        </View>
        <Text style={{ flex: 1, color: accent, fontSize: 21, fontWeight: "700" }}>{headline}</Text>
      </View>
      <Text style={{ ...copy, color: color.ink }}>{message}</Text>
      {r.selected && <Text style={{ ...note, color: accent }}>{"采用第 " + r.selected + " 号清单"}</Text>}
      {r.revokedAt && <Text style={{ ...note, color: accent }}>{"吊销时间 " + date(r.revokedAt) + " UTC"}</Text>}
    </View>
    {!lists && <Scope />}
    {r.serial ? <View style={{ ...panel, gap: 8 }}>
      <Text style={{ ...heading, fontSize: 16 }}>签发证书</Text>
      <Detail label="序列号（十六进制）" value={r.serial} />
      <Detail label="签发机构" value="中国护照国家签名认证机构" />
      <Detail label="芯片访问方式" value={r.protocol ?? "—"} />
      <Detail label="证书到期" value={date(r.expires)} />
      <Detail label="签名验证" value="EF.SOD 与证书链通过" />
    </View> : null}
    <View style={{ gap: 6 }}>
      <Text style={heading}>ICAO PKD 数据源</Text>
      <Text style={note}>{(r.checkedAt ? "查询于 " + date(r.checkedAt) + "  ·  " : "") + "时间均为 UTC"}</Text>
    </View>
    {r.sources.map((item, index) => <Listing item={item} index={index} />)}
    <Action label={lists ? "刷新清单" : "重新查询"} icon="reload" press={() => flow.lookup(lists)} />
    <Action label={lists ? "返回填写" : "完成并清除"} secondary press={() => flow.home(!lists)} />
  </View>;
}

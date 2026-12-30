import { signal, Text, View, type Signal, type InputRef } from "nsh";
import { Input } from "nsh/base";
import mark from "./mark.json";
import { color, Cover, Icon } from "./Art";
import { Action, Link, copy, heading, note, row } from "./Controls";
import type { Flow } from "./flow";

type FieldProps = {
  label: string; id: string; value: Signal<string>; placeholder: string; date?: boolean;
  edit: () => void; bind?: (ref: InputRef) => void; next?: () => void;
};

function Field(props: FieldProps) {
  const focused = signal(false);
  return <View style={{ flex: 1, gap: 8 }}>
    <Text style={{ fontWeight: "600", fontSize: 15, color: color.ink }}>{props.label}</Text>
    <Input testID={props.id} accessibilityLabel={props.label} placeholder={props.placeholder}
      ref={(ref) => { if (ref) props.bind?.(ref); }}
      value={props.value()} maxLength={props.date ? 6 : 9}
      autoCapitalize="characters" autoComplete="off" autoCorrect={false}
      keyboardType={props.date ? "number-pad" : "default"}
      returnKeyType={props.next ? "next" : "done"}
      onChange={({ value }) => {
        const text = props.date ? value.replace(/[^0-9]/g, "") : value.toUpperCase().replace(/[^A-Z0-9]/g, "");
        props.value.set(text);
        props.edit();
      }}
      onSubmit={() => props.next?.()}
      onFocus={() => focused.set(true)} onBlur={() => focused.set(false)}
      style={{ backgroundColor: color.white, borderWidth: 1.25,
        borderColor: focused() ? color.teal : color.line, borderRadius: 13,
        fontSize: 17, height: 54, paddingHorizontal: 14, color: color.ink, placeholderColor: "#7A8C87" }} />
  </View>;
}

export function Form(props: { flow: Flow }) {
  const flow = props.flow;
  let birth: InputRef | undefined, expiry: InputRef | undefined;
  const edit = () => flow.warning.set("");
  return <View style={{ gap: 20 }}>
    <View style={{ ...row, justifyContent: "space-between" }}>
      <View style={row}>
        <View style={{ width: mark.size, height: mark.size, borderRadius: 10, justifyContent: "center", alignItems: "center", backgroundColor: mark.background }}>
          <Icon name="chip" size={mark.glyphSize} tint={mark.gold} />
        </View>
        <Text style={{ color: color.ink, fontSize: 21, fontWeight: "700" }}>签迹</Text>
        <Text style={{ fontSize: 15, color: color.teal, fontWeight: "600" }}>SealTrace</Text>
      </View>
      <Link label="使用说明" press={flow.help}><Icon name="help" size={18} /></Link>
    </View>
    <View style={{ minHeight: 156, justifyContent: "center", overflow: "hidden", backgroundColor: "#0D544A", borderRadius: 21 }}>
      <Cover />
      <View style={{ gap: 9, width: "63%", paddingLeft: 19, paddingVertical: 18 }}>
        <Text style={{ fontSize: 13, color: "#C1E6D9", fontWeight: "600" }}>中国内地电子护照</Text>
        <Text style={{ color: color.white, fontWeight: "700", fontSize: 25 }}>证书吊销查询</Text>
        <Text style={{ fontSize: 14, lineHeight: 21, color: "#E0F1EA" }}>在本机核对签发证书</Text>
      </View>
    </View>
    <View style={{ gap: 16 }}>
      <View style={{ ...row, justifyContent: "space-between", minHeight: 28 }}>
        <Text style={heading}>护照信息</Text>
        {(flow.number() || flow.birth() || flow.expiry()) ?
          <View role="button" onPress={flow.clearInput} style={{ paddingHorizontal: 4, paddingVertical: 5 }}>
            <Text style={{ color: color.teal, fontWeight: "600", fontSize: 14 }}>清空</Text>
          </View> : null}
      </View>
      <View style={{ flexDirection: "row" }}>
        <Field label="护照号码" id="number" placeholder="9 位字母或数字" value={flow.number}
          edit={edit} next={() => birth?.focus()} />
      </View>
      <View style={{ flexDirection: "row", gap: 12 }}>
        <Field label="出生日期" id="birth" placeholder="YYMMDD" date value={flow.birth}
          edit={edit} bind={(ref) => { birth = ref; }} next={() => expiry?.focus()} />
        <Field label="有效期至" id="expiry" placeholder="YYMMDD" date value={flow.expiry}
          edit={edit} bind={(ref) => { expiry = ref; }} />
      </View>
      <Text style={{ ...note, marginTop: -7 }}>日期各填 6 位，例如 1990 年 5 月 8 日填 900508。</Text>
      {flow.warning() ? <Text role="alert" style={{ ...copy, color: color.red }}>{flow.warning()}</Text> : null}
    </View>
    <View style={{ gap: 12 }}>
      <Action icon="nfc" label="开始 NFC 扫描" press={flow.scan} />
      <View style={{ ...row, justifyContent: "center", gap: 5 }}>
        <Icon name="lock" size={15} tint={color.muted} />
        <Text style={note}>信息仅用于连接芯片，不上传、不保存。</Text>
      </View>
    </View>
    <View role="button" testID="sources" accessibilityLabel="查看吊销清单" onPress={() => flow.lookup(true)}
      activeStyle={{ opacity: 0.65 }}
      style={{ ...row, borderTopWidth: 1, borderColor: color.line, paddingTop: 18 }}>
      <Icon name="list" size={21} />
      <Text style={{ flex: 1, fontSize: 15, color: color.ink, fontWeight: "600" }}>查看吊销清单</Text>
      <Text style={note}>ICAO PKD</Text>
      <Icon name="next" size={17} tint={color.muted} />
    </View>
  </View>;
}

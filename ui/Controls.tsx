import { Text, View, type JSX } from "nsh";
import { color, Icon } from "./Art";

export const copy = { fontSize: 14, lineHeight: 22, color: color.muted } as const;
export const note = { fontSize: 13, lineHeight: 20, color: color.muted } as const;
export const heading = { fontSize: 18, fontWeight: "700", color: color.ink } as const;
export const row = { flexDirection: "row", alignItems: "center", gap: 8 } as const;
export const panel = { backgroundColor: color.white, borderRadius: 18, padding: 18, gap: 14 } as const;

export function Action(props: { label: string; press: () => void; icon?: "nfc" | "reload"; secondary?: boolean }) {
  return <View role="button" accessibilityLabel={props.label} onPress={props.press}
    style={{ ...row, justifyContent: "center", minHeight: 54, paddingHorizontal: 14, paddingVertical: 12,
      backgroundColor: props.secondary ? color.mint : color.teal, borderRadius: 15 }}
    activeStyle={{ opacity: 0.72 }}>
    {props.icon && <Icon name={props.icon} size={22} tint={props.secondary ? color.teal : color.white} />}
    <Text style={{ fontSize: 17, fontWeight: "600", color: props.secondary ? color.teal : color.white }}>{props.label}</Text>
  </View>;
}

export function Link(props: { label: string; press: () => void; children?: JSX.Element }) {
  return <View role="button" accessibilityLabel={props.label} onPress={props.press}
    activeStyle={{ opacity: 0.55 }} style={{ ...row, gap: 5, minHeight: 44, paddingHorizontal: 3 }}>
    {props.children}
    <Text style={{ fontSize: 14, color: color.teal, fontWeight: "600" }}>{props.label}</Text>
  </View>;
}

export function Header(props: { title: string; back: () => void }) {
  return <View style={{ ...row, minHeight: 48, gap: 9 }}>
    <View role="button" onPress={props.back} accessibilityLabel="返回" testID="back" activeStyle={{ opacity: 0.6 }}
      style={{ width: 44, height: 44, borderRadius: 22, backgroundColor: color.white, alignItems: "center", justifyContent: "center" }}>
      <Icon name="back" size={23} />
    </View>
    <Text style={{ ...heading, fontSize: 20 }}>{props.title}</Text>
  </View>;
}

export function Scope() {
  return <View style={{ ...row, alignItems: "flex-start", paddingHorizontal: 3 }}>
    <Icon name="shield" size={18} tint={color.muted} />
    <Text style={{ ...note, flex: 1 }}>仅核对护照签发证书。护照是否挂失、注销或可用于出入境，请向签发机关确认。</Text>
  </View>;
}

import { effect, mount, Scroll, Text, View, type ScrollRef } from "nsh";
import { color, Icon, ScanArt } from "./Art";
import { Action, Header, Scope, copy, heading, panel, row } from "./Controls";
import { createFlow, errorText, type Flow } from "./flow";
import { Form } from "./Form";
import { ReportPage } from "./Report";

const steps: Record<string, string> = {
  waiting: "请将手机贴近护照", access: "正在建立安全连接",
  reading: "正在读取签发证书", verifying: "正在验证芯片签名",
};

function Working(props: { flow: Flow }) {
  const flow = props.flow;
  const scanning = () => flow.screen() === "scanning";
  return <View style={{ gap: 26 }}>
    <Header title={scanning() ? "扫描护照" : "核对清单"} back={flow.back} />
    <View style={{ paddingVertical: 28, gap: 20, alignItems: "center" }}>
      {scanning() ? <ScanArt /> :
        <View style={{ alignItems: "center", justifyContent: "center", width: 130, height: 130, borderRadius: 65, backgroundColor: color.mint }}>
          <Icon name="list" size={66} />
        </View>}
      <Text accessibilityLiveRegion="polite" style={{ ...heading, fontSize: 22, textAlign: "center" }}>
        {scanning() ? steps[flow.stage()] ?? steps.waiting : "正在下载并验证吊销清单"}
      </Text>
      <Text style={{ ...copy, textAlign: "center", paddingHorizontal: 17 }}>
        {scanning() ? (flow.ios ? "将 iPhone 顶部贴近护照封面或资料页，感应到芯片后保持不动。"
          : "将手机背面的 NFC 感应区贴近护照封面或资料页，感应到芯片后保持不动。")
          : (flow.listOnly() ? "正在连接 ICAO 的两个公开数据源。" : "芯片读取完成，可以移开护照。比对将在本机进行。")}
      </Text>
      <View style={{ ...row, gap: 6 }}>
        {["waiting", "access", "reading", "verifying"].map((id, i) =>
          <View style={{ height: 5, width: 33, borderRadius: 3,
            backgroundColor: !scanning() || i <= Object.keys(steps).indexOf(flow.stage()) ? color.teal : color.line }} />)}
      </View>
    </View>
    <Action label={scanning() ? "取消扫描" : "返回"} secondary press={flow.back} />
  </View>;
}

function Failure(props: { flow: Flow }) {
  const flow = props.flow;
  const [title, message] = errorText[flow.failure()];
  return <View style={{ gap: 20 }}>
    <Header title="扫描未完成" back={flow.back} />
    <View style={{ ...panel, alignItems: "center", paddingVertical: 36 }}>
      <View style={{ backgroundColor: "#FBEED7", width: 64, height: 64, borderRadius: 32, justifyContent: "center", alignItems: "center" }}>
        <Icon name="alert" tint={color.amber} size={33} />
      </View>
      <Text style={heading}>{title}</Text>
      <Text style={{ ...copy, textAlign: "center" }}>{message}</Text>
    </View>
    <Action label="返回核对信息" press={flow.back} />
    <Action label="清除并退出扫描" secondary press={() => flow.home(true)} />
  </View>;
}

function Help(props: { flow: Flow }) {
  const flow = props.flow;
  const sections = [
    ["填写资料页信息", "使用本人或经持有人同意的中国内地电子护照。填写 9 位护照号码，两个日期按年、月、日各 2 位填写。无需输入姓名或上传照片。"],
    ["贴近芯片", "开启 NFC，取下厚手机壳。点击扫描，将手机顶部或背面贴近护照封面、资料页或封底，感应到芯片后保持不动。"],
    ["核对签发证书", "签迹验证芯片签名文件和签发证书链，再下载 ICAO 发布的中国证书吊销清单，核对签发机构及证书序列号。多个护照可能共用签发证书。"],
    ["保护个人信息", "连接信息只在内存中使用。应用不读取照片、指纹或姓名数据组，不向查询源发送护照信息或证书序列号。扫描成功后清空输入，切到后台会清除本次查询。"],
  ];
  return <View style={{ gap: 17 }}>
    <Header title="使用说明" back={flow.back} />
    {sections.map(([title, message], i) => <View style={{ ...panel, gap: 9 }}>
      <View style={row}>
        <Text style={{ fontSize: 15, fontWeight: "700", color: color.teal }}>{"0" + (i + 1)}</Text>
        <Text style={{ ...heading, fontSize: 16 }}>{title}</Text>
      </View>
      <Text style={copy}>{message}</Text>
    </View>)}
    <Scope />
    <Action label="返回填写" press={flow.back} />
  </View>;
}

function App() {
  const flow = createFlow();
  let scroll: ScrollRef | undefined;
  effect(() => {
    flow.screen();
    scroll?.scrollTo({ y: 0, animated: false });
  });
  return <View style={{ flex: 1, backgroundColor: color.paper,
    paddingTop: "env(safe-area-inset-top)", paddingLeft: "env(safe-area-inset-left)", paddingRight: "env(safe-area-inset-right)" }}>
    <Scroll ref={(ref) => { scroll = ref; }} scrollbar={false} keyboardDismissMode="on-drag" style={{ flex: 1 }}>
      <View style={{ width: "100%", maxWidth: 520, alignSelf: "center", paddingHorizontal: 21,
        paddingTop: 14, paddingBottom: "calc(env(safe-area-inset-bottom) + 32px)" }}>
        {flow.screen() === "form" ? <Form flow={flow} /> :
          flow.screen() === "help" ? <Help flow={flow} /> :
          flow.screen() === "failure" ? <Failure flow={flow} /> :
          flow.screen() === "report" || flow.screen() === "sources" ? <ReportPage flow={flow} /> :
          <Working flow={flow} />}
      </View>
    </Scroll>
  </View>;
}

mount(App);

# 设计系统

> [English](../../en/dev/design-system.md)

vfox-plus 遵循 [Material 3 Expressive](https://m3.material.io/)——2025 年 Material Design
演进：弹簧、更丰富的形状库、强调字体与新组件。本页列出应用使用的标记与组件，
及 mygo 实现的位置。

## 颜色

- 配色由**种子颜色**经 Material 颜色工具 *tonal spot* 变体、**2021** 版颜色工具规约，
  为浅色与深色主题生成，与规约一致。
- 种子为用户允许且桌面可给出的**桌面强调色**（XDG 桌面门户
  `org.freedesktop.appearance accent-color`，回退 GTK 主题），否则为设置中所选颜色。
  默认 vfox 徽标橙 `#F28C1B`。
- 大面积用 surface 容器角色：窗口 `surface`，页面板 `surfaceContainerLow`，列表项
  `surfaceContainer`，突出卡片 `surfaceContainerHighest`。主、次、第三容器标记
  头像。
- 危险操作用 `error`。
- Web 界面（`mygo/gateway/webapp.html` 的 `--m3-*` 变量）以字面值存放默认种子色方案的 48 个角色，它们与 `mygo/ui/mcu` 按该
  种子色算出的角色不同时，`mygo/gateway` 里的测试 `TestTheColoursOfThePageAreTheSchemeOfTheSeed` 会失败。页面读到应用的配色
  方案（[`GET /api/theme`](remote-protocol.md#配色)）之前用这些颜色；应用说颜色变了时页面重新读取。手机端应用不存放颜色表：它与桌面应用用同一个 `ui/kit`，
  按种子为系统给出的浅色或深色外观现算方案。

mygo：`mygo/ui/kit/theme.go` 的 `PaletteFor`，由 `mygo/ui/mcu`（Material 颜色工具的 Go
移植，tonal spot）计算。

## 形状

### 圆角 scale

| 标记 | 半径 | 用途 |
| --- | ---: | --- |
| none | 0 dp | |
| extra small | 4 dp | 分段列表内角、tooltip |
| small | 8 dp | 按下按钮、按钮组内角、chip |
| medium | 12 dp | 文本框、snack bar |
| large | 16 dp | 卡片、菜单、浮动按钮 |
| large increased | 20 dp | 分段列表外角、插件卡片 |
| extra large | 28 dp | 页面板、对话框 |
| extra large increased | 32 dp | |
| extra extra large | 48 dp | |
| full | 50% | 静息按钮、搜索栏、标签 |

mygo：`mygo/ui/kit/draw.go` 的 `Corner*` 常量。

### 形状库与形变

[Material 形状库](https://m3.material.io/styles/shape/overview-principles)的 expressive
形状赋予界面个性：

- **插件头像**按插件名稳定哈希取形（9 边 cookie、4 叶草、sunny、soft burst、
  6 边 cookie、gem、五边形、花、puffy diamond、4 边 cookie、arch、8 叶草），配三组
  颜色之一：primary fixed dim、secondary 与 tertiary 容器。不用 secondary 容器（选中列表项）
  与 primary 容器（vfox 橙等种子下太浅）。形状上写插件的字母：官方插件首字母常常相同，因此各用两个字母
  （`Go`、`Gr`、`Gv`……见 `core.Monogram`），其他名称用首字符。悬停旋转 30°，fast spatial 弹簧。手机应用在列表和图画里都按桌面端的画法画头像，
  网页界面给插件同样的形状与颜色：
  它算同一个哈希（`kit.StableHash`，对 UTF-16 码元做 FNV-1a），并把头像裁剪到该形状的 SVG `clipPath`（在
  `mygo/gateway/webapp.html` 里）。`mygo/gateway` 的测试 `TestTheAvatarsOfThePageAreTheShapesOfTheDesktop`
  在某个形状与 `ui/shapes` 不一致时失败，并打印要粘贴的那一行。
- **空与错误状态**图标置于大形状上。
- **颜色 swatch**选中从圆变成花，微转。
- **加载指示器**在 soft burst、9 边 cookie、五边形、pill、sunny、4 边 cookie、oval 间形变。

形状来自 `mygo/ui/shapes`（`androidx.graphics.shapes` 的 Go 移植）；
`Polygon` 与 `Morph` 把形状或形变变成 `mygo/ui/kit` 绘制的路径。

### 交互形状形变

交互元素随使用改变形状：

- 按钮静息全圆，按下角缩至 8 dp。
- 连接按钮组外角全圆、内角 8 dp；选中按钮全圆，按下按钮内角缩至 4 dp。
- 分段列表项外角 20 dp、内角 4 dp；悬停、按下、选中时内角长至 12 dp。
- 分割按钮菜单打开时尾按钮变圆。

## 字体

应用使用平台无衬线字体（Ubuntu 上 Ubuntu Sans，中文 Noto Sans CJK）与 Material 3
字阶。Material 3 Expressive 为每档加 **emphasized** 重字，用于页面标题、
需注意的列表标题（当前版本）与卡片标题。

| 档 | 常规字重 | Emphasized 字重 |
| --- | ---: | ---: |
| Display、headline、title L | 400 | 500 |
| Title M、title S | 500 | 700 |
| Body L、body M | 400 | 500 |
| Label L、label M | 500 | 700 |

mygo：`mygo/ui/kit/theme.go` 的 `Emph`。

## 文案与密度

三端都尽量少说话。一段文字有用，是因为它帮人理解、判断或操作；布局已经说明的，不再重复。

- **标签不加解释。** 标题和它的控件说明这一行做什么。下面那一行只说控件说不了的：值（`默认`）、
  需要权衡的后果，或之后出错时才会指出的限制。设置是什么、存在哪里、镜像是什么，这些属于文档。
- **格式是空字段里的示例**（`j17`、`17-system`、`KEY=value`），不是它下面的说明。出错时由字段指出错在哪。
- **空列表没有句子。** 它有能填满它的东西：命名别名的按钮，或者一个图标、一个标题和那个操作。
- **页面不用卡片来宣布。** 没有统计下方列表条数的块，也没有通往导航已能到达的页面的快捷入口。
- **没有窗格在等人选择。** 并排时列表已打开第一项，也就是在用的那个；列表之外的添加方式是一个菜单，
  不是每种一个按钮。
- **一节只有标题，没有说明；一页的标题在栏里，没有副标题。**
- **后果只说一次**，在发问的确认框里，不在打开它的那一行里再说。
- **名称在输入的地方解释。** 插件的指南在“按名称安装”对话框里，不在选项里。档案里的须知是没有控件能说的
  几句话，最多三条。
- **图标用来区分行。** 一列行都以同一个图标开头，这个图标什么也没说；设置列表里的每一行各有自己的图标。
- **一行一个操作。** 其他的放进它的菜单：拆分按钮，或溢出按钮。分段控件的各段算一个操作。
- **字号取字号阶梯上的值**（11、12、14、16、22、24、28、32、36、45、57 px）；代码的等宽字体 13 px 按它
  自己的字号算。

### 预算

一个屏幕的普查，网页界面由 `webheap -audit` 做，桌面应用由
`TestTheScreensAreWithinTheBudgets` 做（[怎么做](contributing.md#审查界面)）。这个测试在十四种窗口里画 108 个场景：
1280 dp 宽的浅色和深色，700、412 和 360 dp 宽（应用能打开的最窄窗口），系统把文字放大之后的六种：
360 dp 宽的 130 % 和 150 %，412 dp 宽的 150 %，以及 360、700 和 1280 dp 宽的 200 %，还有三种中文窗口：360 dp 宽的 100 % 和 200 %，
以及 1280 dp 宽。其中 43 个是对话框、菜单或提示的屏幕，还要再多画在三种窗口里：应用能打开的最矮窗口，360 × 480 dp 的 100 % 和 200 %，
以及一个同样矮、1280 dp 宽的：场景先在够高的窗口里走到它的屏幕，再把窗口缩矮，就像人会做的那样，菜单则是从滚动到了的按钮上打开的。
对话框折叠线以下的内容也在这里数到：它的内容会滚到末尾，也会滚到开头和末尾之间的位置，页面上的列表也一样。
任何一个超出预算，测试就失败。
桌面的 1 dp 对应网页界面的 1 px。比这些窗口还高的页面（设置、插件的选项、插件和 Java 发行版的列表：200 % 时最高约 9 500 dp）
画在和它一样高的窗口里，折叠线以下的内容也算在内；带着一个比任何窗口能显示的行数都多的列表的页面（Node.js 的版本）
按它显示出来的行算，会滚动的列表（这一个，以及对话框里的 Java 发行版）还要在它的末尾再画一遍。一个屏幕要满足：

| 普查项 | 预算 |
| ------ | -----: |
| 对比度低于 WCAG AA 的文字（4.5:1；大字 3:1） | 0 |
| 页面比窗口宽 | 否 |
| 页面比窗口高（折叠线以下的内容没有被数到） | 否 |
| 小于 24 px 的控件 | 0 |
| 不在字号阶梯上的字号 | 0 |
| 一行里有两个带文字的按钮的列表行 | 0 |
| 三行或更多行以同一图标开头的列表 | 0 |
| 8 个词以上的句子 | 3 |
| 4 个词以上的说明小字 | 3 |
| 被省略号截断的标题、控件文字和提示文字（一行的，或允许的几行的） | 0 |
| 列表行里画到行内边距之外的控件和文字 | 0 |
| 互相叠画的文字（输入框的标签只比它装的那行文字高出一点，字形碰不到） | 0 |
| 画到它所标注的控件之外的文字 | 0 |
| 操作或面板落在人够不着的地方的对话框和菜单 | 0 |
| 图标表里没有的图标（仅桌面） | 0 |

路径是数据，在任何系统上都算一个词。

中文窗口只按布局的预算来衡量，不按文案的两条（句子和小字）：那两条是按英文单词数的，普查把一个汉字算一个词，
八个字的一句话其实是短句。没有空格的语言还有另一种放不进空间的办法：一个词是连成一片的字符，所以任意字符处断开
（见下面的*长词*）也是它断行的办法。

**更大的文字。** 系统的文字可以放大，预算承诺到 200 %；系统提供的最大字号是 225 %（Windows 的"放大文字"），屏幕也画在 225 % 下，
每种窗口、每种字号下都满足预算。装文字的东西跟着文字变宽：
放不下时，原本在文字旁边的控件移到文字下面（列表项末尾的控件、页头和对话框的操作），分段按钮组先让出内边距和图标，
再退成下拉框（标签页、主题、语言、过滤、配对的地址），按钮、芯片、标签、选项名、分组和卡片的标题，下拉框里显示的那个选项，以及菜单的条目，想要几行就几行，不用省略号截断。
输入框的高度是它的标签加上它那一行所需要的（100 % 时 56 dp），标签和这一行一样宽，按钮旁边的位置不归它；标签是文案，
字段有多宽就换几行，字段也随这些行长高（200 % 下、文字再宽五分之二时，"项目目录"要 252 dp，而项目里使用某个版本的对话框给字段 232 dp，
于是它排成两行）。分组和卡片的标题也是文案，普查会像数提示文字那样数它们被截断的情形；提示是按钮的名字，需要几行就几行。位置本身不随文字变大的东西
最多读到 130 %，最长的标签放不下时还要更小，最小到 100 %：底栏的标签（四个目的地各占窗口的四分之一）、侧栏的标签（侧栏只有 96 dp），
以及形状不随文字变大的头像和项目图块上的字母（`kit.InitialText`）。
底栏跟着标签长高，字体可以把一行排得比标签要求的更高（Noto Sans，以及中文标签里汉字回退到的那个字体，高 2 到 3 dp）：
底栏随之长高，而不是一个只装得下“本该那么高”的一行的固定高度；侧栏的每一项也是，目的地上角标的数字和它们一样大。

**矮窗口。** 窗口可以矮到 480 dp，比 100 % 时的镜像对话框或配对对话框还矮。对话框的标题和操作留在能按到的地方，
中间的内容滚动；菜单的高度是按钮上下两侧较大那一侧的空间，装不下就滚动（`kit.Menu`）。普查会检查这些（`Census.Spilling`）：
对话框的操作画出来了、在对话框里也在窗口里，菜单的面板在窗口里，对话框的任何东西都没有整个画在它外面。

**长词。** 一个没有空格可断的词，名字、地址、路径或链接，比它的空间长时，在任意字符处断开（`kit.Breakable`，
列表项对它的字符串自动这样做）：不用省略号截断，不伸出装它的东西，旁边的东西先移到它下面再考虑断它，
所以只有单独一行也放不下的词才会被断。装这种词的盒子要明确告诉它可以比这个词窄（`MinWidth(0)`）：行里的盒子
最窄不能窄过它最长的词，这个限制会沿着每一层装它的盒子往上传。

跟着文字的宽度要么是量出来的（分段、按钮、指纹的每一行、列表项的空间），要么随文字缩放增长（输入框、仓库的卡片），
没有一个是拿某种字体量一次就写死的宽度。普查在最窄的窗口、带导航栏的窗口和最宽的窗口取 200 %，这是三种布局，
并在空间最紧的地方取 130 % 和 150 %。布局并不保证 200 % 下满足的，更小的字号下也满足，所以中间的字号是看出来的，
不是假设出来的：`VFOX_PLUS_CENSUS_SWEEP=1` 时，`TestTheScreensAreWithinTheBudgetsAtEverySizeOfText` 在四种宽度下取 115、130、150
和 175 %，英文和中文各一遍，CI 在每个平台上都会要求它，沙箱也会；改了布局之后自己也要跑一遍，好在推送前就知道。

**字体。** 布局没有哪一处是照 Ubuntu Sans（图是用它拍的）的宽度写的：宽度跟着字体排出来的文字走。这是要拿出来看的，不是说说的：
`TestTheScreensAreWithinTheBudgetsInTheFontsThatTheSystemChooses` 用系统给 `sans-serif` 和 `monospace` 的字体画这些场景
（日志里写着跑它的机器上那是哪种字体），`TestTheScreensAreWithinTheBudgetsInTheWidestFontsThatTheSystemHas` 用系统和桌面拿来排界面的
字体族里最宽的三个（Verdana、DejaVu Sans、Geneva、Inter 等，由文字引擎量出来；日志里写着每个比 `sans-serif` 宽多少）。两个都取
最窄窗口的 100 % 和 200 %，以及最宽的窗口。Verdana 是每台 Windows 和每台 Mac 都有的、文字字体里最宽的一个，比 Segoe UI 宽 15 %，
比 macOS 的系统字体宽 10 %；在这两个系统上，它不在被测试的字体之列时，测试会失败。选择不是“引擎列出的所有字体族里最宽的”：
那样会选到 Segoe Script、Zapfino 和一个表情字体，没有哪个屏幕是用它们排的。其中最宽的一个也用中文画一遍（360 dp 宽的 100 % 和 200 %，以及 1280 dp 宽），
屏幕上不是中文的部分，SDK 的名字、版本和路径，用它排，汉字则用系统为它们选的字体。

**比任何字体都宽的文字。** 没有哪个系统用比 Verdana 更宽的字体排界面，而译文比这还宽：德语、芬兰语和俄语用来说同样意思的字符，
比英文多三分之一到一半（W3C 建议留三分之一，短的词留得更多）。没有哪台机器有能显示这一点的字体，所以
`TestTheScreensAreWithinTheBudgetsInATextThatIsWider` 像伪本地化工具那样用字距把文字变宽（`kit.Tracking`：标签照它画，每个要量文字的布局也照它量，
并按这台机器上那个字体的一行英文校准）：每种字号下都宽五分之二——360 dp 宽的 100 %、150 %、200 % 和 225 %，700 和 1280 dp 宽的 100 % 和 200 %，英文和中文。
CI 取的机器因此都被卡在它们自己字体都没有的宽度上。底栏和侧栏的标签、输入框和菜单的条目
不满足预算，就是这样找出来的。

CI 在文字引擎和字体不是 Linux 那一套的地方取普查，每个平台不止一个版本，让布局在那里被验证，而不是假设它成立：在 Windows Server 2025、
Windows Server 2022 和 ARM 版 Windows 11 上，DirectWrite 给 `sans-serif` 的是 Segoe UI 和 Arial，给 `monospace` 的是 Cascadia Mono、
Consolas 和 Courier New；在 macOS 26、macOS 15 和 Intel 上的 macOS 15 上，Core Text 给的是系统字体及其等宽版本。这几个平台上都没有
Ubuntu Sans，所以普查本身就是用平台自己的字体画的。Linux 上，任务除了运行器给 `sans-serif` 的 DejaVu Sans（它找出了别的字体没找出的
一个芯片），还装上桌面用来排文字的字体（Adwaita Sans、Cantarell、Noto Sans、Inter、Open Sans、Roboto、Lato、Liberation Sans、FreeSans）。
各屏幕在所有这些字体里都满足预算。普查信的是文字引擎量出来的宽度：`TestTheScreensAreWithinTheBudgetsMeasureWhatTheyDraw` 把底栏的标签
按它用的字重和字号，在默认字体族和最宽的字体族里各画两遍，一遍想多宽就多宽，一遍放进引擎量出的宽度的盒子里；盒子把哪个标签截断了，
或者量出的宽度不是画出来的宽度，测试就失败：在 CI 取的所有平台上，它没有找到一个被量出宽度的盒子截断的标签。普查按这个宽度、精确到
0.05 dp 来判定，因为引擎在宽度比文字想要的少任何一点时都会加省略号。普查原先留的 1 dp 余量，漏过了一个只差 0.4 dp 的标签：macOS 上
Verdana（只有常规和粗体，所以 500 的字重画成粗体）在 360 dp 宽的 200 % 下，底栏里的 *Settings* 画成了 *Settin…*，CI 在三台 Mac 上量到它是 72.26 dp，槽位有 72。

## 动效

Material 3 Expressive 用**弹簧**代替时长与缓动曲线。*spatial* 弹簧移动、缩放、重塑，
可超调；*effects* 弹簧变色与透明度，永不超调。各三档：小组件 fast、局部中页 default、
全屏 slow。质量均为 1。

| 弹簧 | Expressive（阻尼比 / 刚度） | Standard |
| --- | ---: | ---: |
| Fast spatial | 0.6 / 800 | 0.9 / 1400 |
| Default spatial | 0.8 / 380 | 0.9 / 700 |
| Slow spatial | 0.8 / 200 | 0.9 / 300 |
| Fast effects | 1 / 3800 | 1 / 3800 |
| Default effects | 1 / 1600 | 1 / 1600 |
| Slow effects | 1 / 800 | 1 / 800 |

vfox-plus 使用 **expressive** 方案：

| 元素 | 弹簧 |
| --- | --- |
| 按钮、按钮组、分割按钮与列表形状 | fast spatial |
| 头像悬停旋转、颜色 swatch 选中 | fast spatial |
| 导航栏展开收起 | default spatial |
| 导航指示器生长、图标填充 | fast spatial / fast effects |
| 对话框缩放进入 | default spatial（缩放）、default effects（淡入） |
| 页面切换（fade through、shared axis） | Web：淡出淡入用 slow effects，沿轴移动用 default spatial；桌面与手机端应用：新视图就位用 default spatial |
| 波浪进度、波幅 | default spatial / default effects |
| 加载指示器形变 | 0.6 / 200，每 650 ms 一次，加 4666 ms 旋转 |

弹簧中途变目标保持速度， interrupted 动画平滑。只接受时长曲线的 API（对话框）把
弹簧采样为 settle 时间内的曲线；自带曲线的页面切换持续 slow effects 弹簧 settle
时长。

桌面按**动画**设置（[设置](architecture.md#设置)里的 `motion`）动：默认的**跟随系统**用弹簧运动，桌面要求减少动态效果时
不动；**完整**无论桌面要求什么都动；**减弱**什么都不动，弹簧直达目标，不定指示器静止。任何一档里视图都没有转场，
因为转场的子元素所在的图层占内存（见[内存](memory.md#动效与内存)）：旧视图立即消失；界面在动时，新视图用 default spatial 弹簧
就位，上升 24 dp，或在沿轴切换时从它那一侧滑入 30 dp。它只是一个姿态（pose），只重绘而不重新构建视图，也不画图层。桌面要求减少动态效果时，mygo 让数值直达目标，所以“完整”
下弹簧把自己的数值标为不产生运动（`NonMotion`），这是 mygo 里让它照常动的唯一办法；对话框和菜单的姿态（pose）那时也会被
mygo 直接套用，它们改用自己的数值来放大。

Web 界面就是这样的 API：CSS 只有时长和曲线，没有弹簧。它的 `--sp-*` 变量就是六个弹簧：`--sp-NAME-t` 是 settle 所需的毫秒数，
`--sp-NAME` 是阶跃响应采样成的 `linear()` 曲线，取尽量少的采样点，使折线与曲线相差不超过 0.6 %。每个 `transition` 与
`animation` 的时间和曲线都取自它们；对话框在淡入（default effects）的同时缩放进入（default spatial），所以是两个动画。
`mygo/gateway` 的一个测试按 `kit.Expressive` 重新计算这些变量，它们不同、或某条声明带着自己的时长或曲线时失败，并打印该粘贴
的行（一直运行到工作结束的波浪进度与加载指示器除外）。没有 `linear()` 的浏览器沿用此前页面的贝塞尔曲线。手机端应用与桌面一样从同一主题取弹簧；系统要求减少动态效果时，它像桌面“跟随系统”一样照做，弹簧直达目标。

mygo：`mygo/ui/kit/motion.go` 的弹簧与 `AnimateTo`，只在动时绘制，静止时窗口空闲。

动画不逐帧改变文字字号：画出文字的每个字号都是一套单独的字体，其字形与度量一直占着内存；缩放下的文字，mygo
按它显示的大小绘制，缩放变化时每个倍频程取八个字号（见[内存](memory.md#动效与内存)）。只放大缩小一点的文字
（如输入框的浮动标签）按它的某个字号绘制，再用变换缩放，途中只生成几个字号。路程长的，如地图上从无到有长出来的节点，
只让填充的形状长大，文字保持字号淡入。

### 转场

桌面与手机端应用上只画新视图就位的动作，因为转场的图层占内存（见上）。

- 顶级目的地之间：**fade through**。
- 窄窗口里从列表到其中一项（插件或项目）：**shared axis** 横向。
- 详情面板里插件之间、项目之间：**fade through**。
- [任务条](#任务条)在页面里收起与展开。
- 应用内路由打开的页面（许可证）：**fade forwards**。

### 刷新率

120 Hz 下一帧只有 8.3 ms，各端都要在这个预算内：

- mygo：工具包按显示器的刷新率出帧。桌面有变化才出帧（见动效）。窗口由 CPU 绘制时（没有
  GPU，如虚拟机和 WSL），带缩放的转场每帧要重绘整页的每个像素，耗时 10 到 40 ms，所以工具包的
  转场在那里只做淡入淡出（`kit.Env.Software`，由 `Painter.Accelerated` 设置）。
- Web 界面：动画用 `transform` 和 `opacity`，由合成器
  执行、不占页面主线程；不要动画 `left`、`top`、`height`。长列表设置
  `content-visibility: auto`，打开页面时只布局屏幕上的部分（插件卡片在比桌面慢六倍的
  手机上布局要 58 ms，设置后 16 ms）。
- Android：很多手机让普通窗口停在 60 Hz，所以 mygo 的安卓宿主（`SurfaceWindow.kt`）在 Android 11 及以后
  用 `Surface.setFrameRate` 请求显示器的最高刷新率，手机端应用运行在这个宿主里。

## 图画

[总览](ui-spec.md#总览)画两幅图：桌面与手机端应用用 mygo 的画笔（`mygo/ui/picture`），Web 界面画在 canvas 上，
数据来自同一个场景（`mygo/core/scene`，由 `mygo/state/scene` 布局、[`/api/scene`](remote-protocol.md#场景) 回答）：
正在进行的安装，以及在用内容的地图。它们是 Material 3 Expressive 的柔和立体与形状，用配色方案的颜色角色，所以跟随种子色与
深色主题。拖动让传送带绕竖直轴转动，地图还能改变俯视角；松手后视图靠弹簧再转一会儿，拖动不会打开任何东西。手机端应用，
以及触摸屏上的 Web 界面，只左右转动它们，让竖直滑动用来滚动页面。

**进行中**画的是正在运行（否则是最近结束）的安装：vfox 说它到达的阶段（解析、下载、校验、解包与完成）、下载进度，以及
排队数量。用户在“进行中”页眉从五种模式里选一种：连接按钮组，放不下时是带菜单的色调图标按钮；选择会记住：桌面记在设置
（`activityView`）里，手机端记在手机上，Web 界面记在浏览器里。点击打开任务列表。

- **传送带**（默认）：包裹从一站到下一站。每站的标牌在该阶段进行时从圆形变为九边饼干形，结束后变为太阳形，失败时变为
  柔和爆裂形，名称在其上；下载站标牌周围的波浪环表示进度。包裹带着插件头像，随下载填满，被扫描光束检查，解包时打开，里面
  的东西飞上货架，版本落架时撒彩纸；失败时抖动并滑进回收箱。等待中的安装排在传送带起点，货架放着此前装好的版本。窄窗口里
  视图跟随包裹。
- **轨道仪表**：各阶段是一个环上的弧段，环转动使进行中的阶段在顶端；中央的形状在工作时变形，外围是下载的波浪环，排队的
  安装沿椭圆轨道环绕。
- **织机**：每个安装在经线上织一行，进行中的那行由梭子织到它的进度；结束的行保留结果：成功是整行，失败是断开，取消是短
  行。
- **船闸**，用地图的语言：安装是一条船，依次通过四道船闸（每个阶段一道），闸内水位随阶段上涨（下载阶段按下载进度），阶段
  结束时闸门落下，船最后驶入版本水库。失败时船沉没。
- **节拍**：每个阶段一条轨道，音符沿轨道落到底线并绽开成形状。音符落在进行中阶段的轨道上，下载时更密，vfox 每说一行再落
  一个，这行写在轨道下面。

**地图**是一片流域：插件是后方的泉眼，被使用的版本是途中的水潭，项目与全局版本是前方的小岛，由河流相连。缺失的版本是干涸
的河床；安装中的版本按安装进度用第三色把河床注满，并带旋转指示。一个地带超过六个节点时分成多行，左右交错排列。指向某个
节点，或用方向键移到它上面（左右键在一个地带内从一侧到另一侧依次移动，上下键移到相邻地带最近的节点），会点亮它使用的与
使用它的节点，淡化其余；点击、回车或空格打开它。地图初始正对观看者，俯视角在 21° 到 62° 之间（窄窗口看得更俯一些）、左右
各可转 52°，并按需缩小以保持完整可见。出现时节点的形状长到位、名称淡入，版本的药丸整体淡入；指向节点时长大的是它的
形状或药丸，不是文字。名称与药丸用字号阶梯上标签的字重，插件的首字母与头像一样。

在用版本、插件或项目（连同全局版本）超过 12 个（窄窗口 8 个）时地图是**拥挤**的，例如装满 vfox 官方插件时。这时每个
在用版本并入它插件的泉眼（`scene.Map.Merged`），泉眼在名称下显示最需要关注的那个版本（安装中的优先，其次缺失的、全局的、
最新的）以及其余在用版本的数量（`+2`）；指向它时最多列出三个版本。泉眼在后方分行排列（窄窗口每行四个、中等窗口五个、
宽窗口七个；相邻版本标签会相碰时更少，最少三个，例如窄手机上用大字号时），项目在前方分行，隔行错开半格；图画随行数增高，
最高 1200 dp 乘以图中文字的缩放。河流变细，静止的河流颜色浅、没有河岸和水流，直到指向它连接的节点；节点淡入而不放大、
没有阴影，并且在像素内站在同一位置，使每种形状和图标在字形图集里只占一张蒙版，手机上图画的内存因此不超预算。上下方向键移到
后一行或前一行。

动效沿用[弹簧](#动效)，只在有东西动时出帧：安装进行或结束时“进行中”的画面每秒 30 帧；地图的水流每秒 24 帧，只在地图出现
时流入的 1.4 秒及其后的 6 秒、指针或键盘停在地图上时、以及有安装时流动。拥挤地图上静止的河流没有水流，地图出现之后，水只在
有安装时、以及在 GPU、手机和 Web 界面上某个节点点亮时继续流动。由电脑的处理器绘制时，整幅水流的一帧可能长过两帧之间的
时间，安装时只有水头和版本的旋转指示在动。静止的页面不画任何帧；减弱动效时图画静止，按到达的阶段直接呈现。

图中文字随系统文字大小（Web 界面中随页面根元素的字号）放大到最多 130 %，再大名称会互相碰撞。图画所说的内容旁边另有可无限放大的文字：进行中下面的阶段，
以及在用版本的列表。图画可获得键盘焦点（带焦点环），无障碍名称说明所展示的内容，地图还包括键盘所在的节点。

## 组件

| 组件 | 规约 | mygo |
| --- | --- | --- |
| 导航栏（折叠 96 dp、展开 240 dp，带菜单按钮） | [Navigation rail](https://m3.material.io/components/navigation-rail) | `ui/kit/nav.go` 的 `NavRail` |
| 导航条（窄窗口） | [Navigation bar](https://m3.material.io/components/navigation-bar) | `ui/kit/nav.go` 的 `NavBar` |
| 连接按钮组（单选） | [Button groups](https://m3.material.io/components/button-groups) | `ui/kit/group.go` 的 `ButtonGroup` |
| 分割按钮 | [Split button](https://m3.material.io/components/split-button) | `ui/kit/button.go` 的 `Button` |
| 图标按钮（expressive 尺寸形状） | [Icon buttons](https://m3.material.io/components/icon-buttons) | `ui/kit/button.go` 的 `IconButton` |
| 常规按钮（按下形状形变） | [Buttons](https://m3.material.io/components/buttons) | `ui/kit/button.go` 的 `Button` |
| 加载指示器（含式与裸式） | [Loading indicator](https://m3.material.io/components/loading-indicator) | `ui/kit/loading.go` 的 `LoadingIndicator` |
| 波浪线性进度（确定与不定） | [Progress indicators](https://m3.material.io/components/progress-indicators) | `ui/kit/loading.go` 的 `WavyProgress` |
| 分段列表 | [Lists](https://m3.material.io/components/lists) | `ui/kit/list.go` 的 `ListGroup`、`ListItem` |
| 筛选 Chip | [Chips](https://m3.material.io/components/chips) | `ui/kit/chip.go` 的 `FilterChip` |
| 搜索栏、卡片、对话框、菜单、snack bar、开关、文本框 | Material 3 | `ui/kit` 的 `SearchBar`、`Card`、`Menu`、对话框与 snack bar，`ui/kit/theme.go` 定制 |
| [任务条](#任务条) | [Cards](https://m3.material.io/components/cards) | `ui/kit/dock.go` 的 `TaskDock` |
| [运行环境](ui-spec.md#运行环境)切换器与条目，带健康标记 | [Navigation rail](https://m3.material.io/components/navigation-rail)、[Lists](https://m3.material.io/components/lists) | `ui/kit/nav.go` 的 `NavSwitcher`、`ui/kit/context.go` 的 `ContextItem` |

导航栏的切换器是菜单按钮下方的一块表面（`surfaceContainerHighest`，大圆角）：折叠时是 56 dp 的方块，图标在名称上方；展开时是一条带图标、名称、状态行和选择标志的栏，栏展开时两者交叉淡变。健康标记在图标右上角：可用为 `primary` 圆点，未运行为描边圆点，受限为警告标志、失败为错误标志（均为 `error` 色）；条目的状态在失败时用 `error` 色书写，受限时在前面加警告标志。页面当前显示的环境，其图标底色为 `primaryContainer`。

### 任务条

运行中工作的[任务条](ui-spec.md#任务条)是一张 `surfaceContainerHigh` 卡片，加大的大圆角（20 dp），在页面下方，窄窗口里在
导航条上方。

- 任务运行时：32 dp 的加载指示器，`titleSmall` 标题，`bodySmall`（`onSurfaceVariant`）状态，尾部按钮（取消的图标按钮与一个
  文本按钮）；进度已知时下方是波浪进度。
- 失败时：填充的错误图标，`error` 色的错误信息，最多两行的摘录（完整内容在任务列表里）。
- 放不下时按钮排到文字下方；snack bar 在任务条上方（`kit.Env.Dock`）。snack bar 和对话框画在整个窗口之上，
  并避开系统覆盖的部分（手机的系统栏、挖孔和键盘）；对话框的遮罩盖住整个窗口。
- 普查把它当作固定在页面底部，和导航条一样：页面在它上方结束。

### 手机端应用

手机端是 mygo 原生应用（`mygo/phone`）。界面由 `ui/kit` 的组件搭成，与桌面应用是同一套组件、
同一主题（种子色 `#F28C1B`）。它不显示网页，而是通过远程服务的 API 工作，界面与网页界面的功能
一致（总览、项目、工具链、设置四个目的地，任务条，以及配对页）。构建与签名见
[packaging-android.md](packaging-android.md)。

### 波浪进度指示器

- 轨道与指示器 4 dp 粗、圆端；间距 4 dp。
- 指示器 `primary`，轨道 `secondaryContainer`。
- 波幅 3 dp，每秒走一波长。确定 40 dp 波长，不定 20 dp。
- 确定：10% 以下与 95% 以上波形压平，轨道末端 2 dp 停指示。

### 筛选 Chip

- 高 32 dp，内边距 12 dp，标签 `labelLarge`。关：8 dp 胶囊，1 dp `outlineVariant` 描边，内容
  `onSurfaceVariant`。开：`secondaryContainer` 胶囊，内容 `onSecondaryContainer`，无描边，前面有勾号。
- 状态变化时 Chip 用快速空间弹簧形变：筛选开启时圆角从 8 dp 长到整个高度，描边淡出，填充淡入，18 dp 的勾号
  通过撑宽 Chip 滑入；按下时圆角收到 4 dp。
- 一行 Chip 可换行；同一行的 Chip 互为“或”。Web 界面用 CSS（`.chip`）画同样的 Chip，圆角相同，弹簧相同
  （`--sp-fast-spatial`）。

### 加载指示器

- 默认 48 dp；指示器占 38/48。
- 裸式：`primary`。含式：`primaryContainer` 圆上的 `onPrimaryContainer`。

## 图标

图标为 [Material Symbols](https://fonts.google.com/icons) **Rounded** 风格，字重 400、
grade 0、optical size 24：选中导航目的地图标填充（`FILL` 1），其余描边（`FILL` 0）。
图标与含义见 [`shared/icons.json`](../../../shared/icons.json)，它同时锁定图标的来源：npm 包
[`@iconify-json/material-symbols`](https://www.npmjs.com/package/@iconify-json/material-symbols)
（Apache-2.0，1.3 MB；锁定其版本与 tarball 的 SHA-512）。`vfxtool prepare` 首次把它下载到缓存、
校验后切出所用符号的 SVG（`SYMBOL.svg` 描边、`SYMBOL-fill.svg` 填充），所以仓库里不提交任何图标。
mygo 以文本颜色绘制 SVG（`ui.Icon`），应用因此不带图标字体；导航与按钮的填充动画是描边与填充两个图标的
交叉淡入淡出，SVG（共约 70 KB）在首次绘制某图标时才解析。

手机端应用用同样的 SVG 画同一套符号：它的构建与桌面应用一样内嵌 `shared/icons.json` 所指定的图标，`ui/kit` 以文本颜色绘制它们，
所以手机端应用不需要为此添加任何东西。它的启动器图标另有来源，由 `vfxtool appicon` 绘制（见[应用图标](#应用图标)）。

### 应用图标

应用图标是 vfox 标志里的狐狸，用 Material 3 Expressive 的形状语言重新绘制
（[`shared/packaging/linux/dev.vfox.VfoxPlus.svg`](../../../shared/packaging/linux/dev.vfox.VfoxPlus.svg)）。

- **形象。** 与 version-fox 组织头像是同一只狐狸：橙色的脸，奶油色脸颊围成一个
  "V"，奶油色内耳，深色鼻子和带高光的圆形深色眼睛。没有描边，转角像形状库的
  形状一样用大圆角。两只耳朵与两侧脸颊的毛簇构成的轮廓，在 16 px 下仍是狐狸。
- **底板与光晕。** 靛蓝底板（皮毛的对比色），狐狸身后是形状库的 9 边 cookie，
  作柔和的光晕。
- **颜色。** 皮毛自上而下 `#FFB63F` 至 `#FF8419`，脸颊 `#FFFFFF` 至 `#FFE7CB`，
  内耳 `#FFE3C4`，眼睛和鼻子 `#17123F`；底板自左上至右下 `#5444E4` 至
  `#1B1268`；光晕为白色，不透明度 12% 至 3%。
- **易辨认。** 一个大而简单的形状，没有文字。在成品图上实测，皮毛与身后背景的
  对比度不低于 3.2:1（WCAG 对图形要求 3:1），脸颊不低于 5.9:1，眼睛与皮毛不低于
  7.1:1。桌面上狐狸占底板三分之二；安卓上它位于自适应图标 66 dp 的安全区内，
  圆形、方圆与圆角方形遮罩都能完整显示。

一幅图服务所有平台：

| 平台 | 文件 | 说明 |
| --- | --- | --- |
| Linux | [`shared/packaging/linux/dev.vfox.VfoxPlus.svg`](../../../shared/packaging/linux/dev.vfox.VfoxPlus.svg) | 母版，方圆底板。`vfxtool build-deb` 装为可缩放图标。旁边的 AppStream 元数据写明软件中心垫在图标后面的颜色：浅色主题 `#FFDCC1`，深色主题 `#6B3B04`，即 vfox 橙配色的主容器色（Web 界面的 `--m3-primary-container`）。 |
| 安卓启动器 | `mygo/phone/resources` 里的 `icon.png` 与 `icon-foreground.png`，由 `vfxtool appicon mygo/phone/resources` 写出，并由 [`mygo/phone/mygo.json`](../../../mygo/phone/mygo.json) 指定 | 启动器图标，以及 Android 8.0 起的自适应图标：前景是铺满的底板、光晕与狐狸，背景 `#1B1268` 显示启动器移动前景时露出的地方。自适应图标没有单色层：`mygo.json` 只指定前景与背景。 |
| Windows | `.msix` 里的 `Assets/*.png` | 不提交任何图片，故由 `vfxtool build-msix` 用同样的路径（[`shared/tooling/internal/appicon`](../../../shared/tooling/internal/appicon)）绘制。 |
| Web 界面 | [`mygo/gateway/favicon.svg`](../../../mygo/gateway/favicon.svg) | 底板与狐狸，去掉光晕，狐狸更大，16 px 下仍可辨认。网关的每个页面都把它以 data URI 内联（`favicon.go`），页面不为图标另发请求；Web 界面用它作导航栏的品牌标志，Web 应用清单把它写成已安装应用的图标（尺寸为 `any` 的 SVG 图标是 Chromium 接受用于安装的图标）。 |

SVG 是母版：`appicon` 绘制的图标（手机端应用的图标与 Windows 磁贴）与 favicon 重复它的路径，不一致时 `shared/tooling`（针对 `appicon`）与
`mygo/gateway`（针对 favicon）里的 `go test` 失败。

<div align="center">

# mygo-ui-sdk

**面向 MyGo 原生界面的 Tahoe 控件、可组合交互和无障碍测试**

[![Go](https://img.shields.io/badge/Go-1.27.5-00ADD8?style=flat-square)](#-快速开始)
[![MyGo](https://img.shields.io/badge/MyGo-v1.0.0--beta.16-0A84FF?style=flat-square)](#-快速开始)
[![License](https://img.shields.io/badge/License-MIT-10B981?style=flat-square)](LICENSE)
[![CI](https://img.shields.io/github/actions/workflow/status/Lumiaqian/mygo-ui-sdk/ci.yml?branch=main&style=flat-square&label=CI)](.github/workflows/ci.yml)

Retained + Signals · Tahoe 内容窗与玻璃控件 · 键盘与 VoiceOver · 响应式裁切测试

[核心功能](#-核心功能) · [API 速查](#-api-速查) · [快速开始](#-快速开始) · [项目结构](#-项目结构) · [本地验证](#-本地验证)

</div>

---

`mygo-ui-sdk` 基于固定版本 `github.com/egoist/mygo v1.0.0-beta.16` 的公开 UI API。升级时请显式指定 MyGo 预发布版本，避免 `@latest` 选中旧的稳定版。视图挂载时构建元素，信号与 `style` 绑定更新其状态。SDK 提供 macOS Tahoe 风格控件、自定义控件的交互和无窗口验收工具。

## ✨ 核心功能

### Tahoe 控件

- `WithTheme` 为子树和弹层提供固定配置。用 `WithThemeFunc(cfg.Get, build)` 绑定 `*ui.Signal[tahoe.Config]`，即可在保留现有控件的情况下切换外观、强调色和玻璃模式。
- `PanelHeader` 按窗口几何中心布置标题，为原生窗口按钮和右侧内容预留空间。标题放不下时采用起始对齐并单行省略。使用 `PanelHeaderWith` 和 `HeaderLeading` 可显式选择起始对齐。
- `GroupedList` 在一张卡片内排列任意高度的设置行。可设置标题、页脚和分隔线的起止缩进，RTL 下自动镜像，传入 nil 可省略条件行。
- `SwitchWithContent` 保留整行的开关角色、拖动和键盘操作。用回调添加图标与副标题，传入独立的无障碍名称。
- `SegmentedControl` 用稳定 `Key` 标识控件，用本地化 `Label` 命名单选组。通过 `FillWidth` 和 `MaxWidth` 约束分段，依次减少水平内距、按文字宽度分配各段、为剩余过长文字加省略号。透镜跟随段位实际尺寸。设置 `AccentSelection: true` 后，选中的分段使用主题强调色和对应的对比文字色。
- `Select` 沿用 MyGo `SelectBase` 的鼠标、键盘与无障碍行为。弹层与触发器间隔 6 点，高亮行为无外框背景，当前选项保留勾号。
- `SettingsSection`、`FormRow` 和 `ScrollBody` 提供行分隔、统一对齐、窄窗堆叠、外侧滚动条和底部安全留白。
- `Switch` 与分段在按住、拖动、松手回弹时保持连续，并响应减少动态效果。静止开关旋钮为纯白，深色分段保持可辨识的选中透镜。`GlassGroup` 的独立玻璃面板保持间隙。`TextInput` 保留深色边界。`StatusBadge` 和主按钮在高对比模式下增加描边。

### 交互与验收

- `behaviors.Reorder` 支持同一列表内拖放排序。`Bind` 可指定整行或拖动手柄，向上和向下按钮可复用 `Move`。只有释放到有效目标后才会交付重排副本。
- `behaviors` 提供一维拖拽、单焦点分段、单选组、工具栏、标签导航、浮动定位和轻量关闭。
- `uitest` 检查可访问名称、角色、重复标签、焦点、键盘漫游、角色在亮暗和左右方向中的一致性，以及视口裁切和文字省略。

## 📖 API 速查

| 用途 | 入口 |
| --- | --- |
| 连续手势 | `behaviors.TrackDrag`、`SwitchTrack`、`SegmentedTrack` |
| 选择与导航 | `behaviors.SegmentedGroup`、`RadioGroup`、`NavList`、`Toolbar`、`Reorder` |
| 视口与关闭 | `behaviors.PlaceFloating`、`OnDismiss` |
| 样式与作用域 | `tahoe.WithTheme`、`WithThemeFunc`、`ContentPanel`、`Card`、`GlassPanel`、`FloatingCapsule`、`GlassGroup`、`MediaGlass`、`MediaPill`、`Icon` |
| 标题、表单与滚动 | `tahoe.PanelHeader`、`PanelHeaderWith`、`SettingsSection`、`GroupedList`、`FormRow`、`ScrollBody` |
| 信号绑定的选择与编辑 | `tahoe.SegmentedControl`、`Select`、`Switch`、`SwitchWithContent`、`TextInput` |
| 反馈与操作 | `tahoe.StatusBadge`、`Primary.Button`、`IconToolControl` |
| 无障碍与焦点 | `uitest.Audit`、`AssertAgentReady`、`AssertThemeParity`、`AssertDirectionParity`、`AssertKeyboardTabOrder`、`AssertRovingFocus` |
| 布局与截图 | `uitest.CheckFirstScreen`、`CheckNoClip`、`AssertNoClip`、`AssertResponsiveMatrix`、`SaveThemeSnapshots`、`Compare` |

## 🚀 快速开始

在当前源码目录启动示例。MyGo 的 1.0 API 与 SDK 旧版发布标签的 API 不兼容。

```sh
go run ./examples/tahoe -locale zh-Hans -appearance light
```

将模型状态作为信号传给控件。局部样式使用 `Style`，用户操作通过事件回调处理。实际窗口应将 `PanelHeader` 放在 `ContentPanel` 的第一个子节点。

```go
import (
    "github.com/Lumiaqian/mygo-ui-sdk/tahoe"
    "github.com/egoist/mygo/ui"
)

func preferences() {
    sort := ui.NewSignal(0)
    tahoe.WithTheme(tahoe.Config{}, func() {
        tahoe.ContentPanel(nil).Children(func() {
            tahoe.PanelHeader(nil, "偏好设置", nil)
            tahoe.ScrollBody(func() {
                tahoe.SettingsSection("常规", func() {
                    tahoe.FormRow(tahoe.FormRowOptions{
                        Label: "排序方式",
                        Control: func() {
                            tahoe.Select(sort, tahoe.SelectOptions{
                                Key: "sort-order", Label: "排序方式",
                                Options: []string{"标题", "最近打开"},
                            })
                        },
                    })
                })
            })
        })
    })
}
```

迁移旧用法时，将即时模式函数改成 `func()`。用 `ui.Current()` 获取窗口服务，用 `ui.NewSignal` 保存状态，用 `OnClick` 和 `OnChange` 响应输入。依赖状态变化的条件分支或列表通过 `ui.Show`、`ui.For` 或 `ui.Dynamic` 更新。更多示例见 [固定版本迁移指南](https://github.com/egoist/mygo/blob/v1.0.0-beta.16/docs/ui/migration.md) 和 [State and Keys](skills/mygo-ui/references/state-and-keys.md)。

将当前仓库随附的指引交给编程 Agent。要安装 GitHub 上的版本，可使用 `npx skills add Lumiaqian/mygo-ui-sdk --skill mygo-ui`。

## 🏗 项目结构

| 目录 | 职责 |
| --- | --- |
| [`tahoe`](tahoe) | 内容窗、玻璃和设置控件 |
| [`behaviors`](behaviors) | 保留键盘、指针和无障碍语义的无样式部件 |
| [`uitest`](uitest) | 基于 MyGo `ui.Tester` 的无障碍和布局断言 |
| [`examples/tahoe`](examples/tahoe) | 可运行设置窗口和多态矩阵 |
| [`examples/demo`](examples/demo) | 无样式行为组合用例 |
| [`skills/mygo-ui`](skills/mygo-ui) | Agent 指引与防裁切清单 |
| [`llms.txt`](llms.txt) | 仓库级能力索引 |

## 🛠 本地验证

```sh
go test -race ./...
CGO_ENABLED=0 go test ./...
go run github.com/egoist/mygo/cmd/mygo@v1.0.0-beta.16 vet .
TAHOE_SNAPSHOTS="$PWD/snapshots" go test -count=1 ./examples/tahoe
```

在英文、150% `TextScale` 和应用最小窗体下执行 `AssertNoClip`，同时复核实际截图。`AccessInfo.Bounds` 描述节点的可见交集，部分裁切的节点仍可为 `Offscreen=false`。用扩宽扩高的参考和 `Element.Truncated()` 一起核对，逐个声明允许的省略和滚动裁切。真实窗口需要另外验证原生标题栏、鼠标、焦点和玻璃效果。[测试指引](skills/mygo-ui/references/testing-and-a11y.md)

[CI](.github/workflows/ci.yml) 在 Linux 和 macOS 运行固定版本的 `mygo vet`（包含 `go vet ./...`）、无 CGO 测试和竞态测试。

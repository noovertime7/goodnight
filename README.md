# goodnight

一个在 Windows 本机运行的中文软件工厂交互原型。工作台汇集阻塞、待审批和待复验的任务。点开一行可以查看原因和证据，进入工厂地图则能按团队查看各自的任务看板。

**当前是模拟环境。** 不需要访问令牌。不会连接 GitHub、执行 Codex 或 AGY、修改项目文件、发起真实 PR 或自动合并。页面中的数量和验收进度来自当前 SQLite 里的演示记录。

## 启动

将 `goodnight.exe` 放在自己有写入权限的文件夹里，双击运行。默认浏览器会打开 [本机工作台](http://127.0.0.1:17763/)。如果浏览器没有自动打开，按运行窗口显示的地址访问。关闭运行窗口即可停止服务。

源码构建需要 Go 1.25 或更高版本。前端已嵌入程序，运行时不需要 Node.js。

```powershell
go build -trimpath -ldflags "-s -w" -o goodnight.exe .
.\goodnight.exe
```

端口被占用时可以运行 `.\goodnight.exe -port 0` 自动选取空闲端口。仅打印地址可加 `-no-open`。程序只监听本机回环地址，请在单用户开发环境中使用。

## 第一次体验

1. 工作台的 **待你处理** 按阻塞或复验失败、审批、待复验的顺序排列。初始示例中，#125 可查看读取文件受阻，#122 可审批，#121 可记录合并后的复验结果。
2. 点击 **夜班工厂**，在五列看板中查看任务。通过 **成员与规则** 了解七个模拟角色，点击任一工作记录可打开对应问题。回到工作台后，点 **新建工厂**，输入目标并按回车，核对配置、填写名称，再点 **启动模拟工厂**。
3. 新建 Issue，逐行写验收条件。选 Codex 或 AGY 负责开发，另一个角色负责独立复核。
4. 模拟派发后关联 PR。一个问题可以跨仓关联，每个仓库至多关联一个 PR。填写开发证据，再提交验证。
5. 勾选验收项并写下复核记录，或说明原因退回。退回会清空当前验收状态，历史记录仍可追溯。只有审批通过后才会模拟合并。
6. 分开记录合并和复验的结果。复验失败仍可再次复验。

按 `Ctrl K` 搜索标题、仓库或编号。按 `Esc` 关闭详情，再按一次可退出从工作台或看板发起的搜索。通过左侧导航切换问题、PR、审批和工厂。同一窗口中切换页面会保留列表筛选和阅读位置，刷新后清除。窄屏下点左上角展开导航。参考项目收在 **使用说明** 中，只有主动打开外链才会访问相应仓库。

## 数据

SQLite 文件默认在程序旁的 `data/prototype.sqlite3`。用 `-db` 指定其他位置。已提交的工厂、问题、PR、证据和状态保存在本地，未提交的表单不会自动保存。两个窗口同时修改时，较旧的窗口会收到冲突提示。每次保存的整板数据上限为 4 MiB。

关闭程序后可以复制数据库做备份。左下角的帮助中可以重置演示，重置前会要求确认。不要输入真实凭据或业务隐私数据。

## 验证

```powershell
go mod verify
go test -count=1 ./...
go vet ./...
```

浏览器回归需要本机已构建的 `goodnight.exe`、Node.js 和 Playwright Chromium。若已有 Playwright，可用 `PLAYWRIGHT_PATH` 指向其模块目录，否则在独立的测试目录安装。完成准备后在项目根执行 `node smoke.cjs`，测试自动创建独立的 `.smoke-*` 目录，保留截图和测试库。

## 参考与边界

工作流程参考 [软件工厂概念演示](https://x.com/0xCodez/status/2137619388945604997)，独立实现中文交互。项目与 Lauren Tan、Grok Bot、Cursor 没有官方隶属关系。

- [poteto/noodle](https://github.com/poteto/noodle) 提供用技能编排任务的开源实现。后续可评估其任务队列和执行器接口。
- [pstack](https://github.com/cursor/plugins/tree/main/pstack) 和 [verification-skill-example](https://github.com/poteto/verification-skill-example) 提供工程流程和按功能验收的范例。
- [pdparchitect/noodle](https://github.com/pdparchitect/noodle/blob/main/docs/harness-setup.md) 是同名的另一个项目，可参考其对多种执行器的支持。

以上项目均未接入本原型。未来接入时，GitHub 作为真实 Issue 和 PR 的来源，演示库与真实数据分开。

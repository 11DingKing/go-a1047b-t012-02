# Bug Reproduction

## 包的性质

当前 test_model_fix 保存的是被测模型修复后的结果源码，不是初始含 Bug 源码。要复现原始缺陷，必须检出下面固定的 parent SHA；不要在当前修复结果源码上期待重新出现修复前失败。生成系统使用的可信验证补丁和完整验证日志仅在本地留存，不提交到结果分支。

## 问题现象

舱单里混进了一堆空白明细，帮我修一下。

现象：

1. 一个航次上锁定了 2 笔舱位、另有 1 笔只缴了订金还没锁定。报关行准备舱单后，舱单里居然有 5 条明细：前 3 条全是空的（订舱号、货代号都是空字符串，TEU 是 0），后 2 条才是真实的已锁定订舱。
2. 空白条数正好跟航次上订舱总数对得上：订舱总数从 3 笔涨到 4 笔，空白条也跟着多一条。
3. 更极端的情形：一个航次上只有 3 笔还没锁定舱位的订舱，按规定舱单该是空的，实际却返回 3 条全空明细。
4. 跨航次也串了：V1 上 1 笔已锁定、V2 上 1 笔已锁定，读 V1 的舱单会拿到 3 条（2 条空 + 1 条真实）。
5. 报关行拿这份舱单去申报，空白明细没有订舱号和货代号，直接被驳回；舱单版本号和冻结/解冻那套流程本身是正常的。

复现：建一个航次，锁定 2 笔舱位、再留 1 笔只缴订金的，然后准备舱单并打印明细条数和每条内容。

期望行为：
- 舱单明细必须与已锁定舱位的订舱一一对应，条数等于已锁定笔数，不能有任何空白填充行；
- 每条明细都要带订舱号、货代号、货物类目和正数 TEU，且与订舱本身一致；
- 未锁定舱位的订舱不出现在舱单上；一笔都没锁定时舱单明细为 0 条；
- 别的航次的订舱不能出现在本航次舱单上。

修完请保证 go test -timeout=120s -count=1 ./... 全绿。

## 含 Bug 版本

- 仓库：11DingKing/go-a1047b-t012-02
- 仓库地址：https://github.com/11DingKing/go-a1047b-t012-02.git
- parent SHA：d48f81045314437c6baf585750521cb81280a5b6

## 复现步骤

```bash
git clone -- https://github.com/11DingKing/go-a1047b-t012-02.git bug-repro
cd bug-repro
git checkout --detach d48f81045314437c6baf585750521cb81280a5b6
go test -timeout=120s ./internal/service/ -run "^TestManifest(ListsOnlyConfirmedBookings|IsEmptyBeforeAnyConfirmation|IgnoresOtherVoyages)$" -count=1 -v
```

## 双架构完整错误信息

### linux/amd64

- 容器内复现预期退出码：1
- 容器内复现实际退出码：1

stdout：

```text
$ go test -timeout=120s ./internal/service/ -run "^TestManifest(ListsOnlyConfirmedBookings|IsEmptyBeforeAnyConfirmation|IgnoresOtherVoyages)$" -count=1 -v
=== RUN   TestManifestListsOnlyConfirmedBookings
    manifest_entries_test.go:46: manifest has 5 entries, want 2 (one per confirmed booking): [{BookingID: ForwarderID: CargoCategory: TEU:0} {BookingID: ForwarderID: CargoCategory: TEU:0} {BookingID: ForwarderID: CargoCategory: TEU:0} {BookingID:BKG-1 ForwarderID:F1 CargoCategory:power_battery TEU:1} {BookingID:BKG-2 ForwarderID:F1 CargoCategory:power_battery TEU:1}]
--- FAIL: TestManifestListsOnlyConfirmedBookings (0.00s)
=== RUN   TestManifestIsEmptyBeforeAnyConfirmation
    manifest_entries_test.go:87: manifest has 3 entries, want 0 before any booking is confirmed: [{BookingID: ForwarderID: CargoCategory: TEU:0} {BookingID: ForwarderID: CargoCategory: TEU:0} {BookingID: ForwarderID: CargoCategory: TEU:0}]
--- FAIL: TestManifestIsEmptyBeforeAnyConfirmation (0.00s)
=== RUN   TestManifestIgnoresOtherVoyages
    manifest_entries_test.go:107: V1 manifest has 3 entries, want 1: [{BookingID: ForwarderID: CargoCategory: TEU:0} {BookingID: ForwarderID: CargoCategory: TEU:0} {BookingID:BKG-1 ForwarderID:F1 CargoCategory:power_battery TEU:1}]
--- FAIL: TestManifestIgnoresOtherVoyages (0.00s)
FAIL
FAIL	arcticexpress/internal/service	0.044s
FAIL

```

stderr：

```text
(empty)
```

### linux/arm64

- 容器内复现预期退出码：1
- 容器内复现实际退出码：1

stdout：

```text
$ go test -timeout=120s ./internal/service/ -run "^TestManifest(ListsOnlyConfirmedBookings|IsEmptyBeforeAnyConfirmation|IgnoresOtherVoyages)$" -count=1 -v
=== RUN   TestManifestListsOnlyConfirmedBookings
    manifest_entries_test.go:46: manifest has 5 entries, want 2 (one per confirmed booking): [{BookingID: ForwarderID: CargoCategory: TEU:0} {BookingID: ForwarderID: CargoCategory: TEU:0} {BookingID: ForwarderID: CargoCategory: TEU:0} {BookingID:BKG-1 ForwarderID:F1 CargoCategory:power_battery TEU:1} {BookingID:BKG-2 ForwarderID:F1 CargoCategory:power_battery TEU:1}]
--- FAIL: TestManifestListsOnlyConfirmedBookings (0.00s)
=== RUN   TestManifestIsEmptyBeforeAnyConfirmation
    manifest_entries_test.go:87: manifest has 3 entries, want 0 before any booking is confirmed: [{BookingID: ForwarderID: CargoCategory: TEU:0} {BookingID: ForwarderID: CargoCategory: TEU:0} {BookingID: ForwarderID: CargoCategory: TEU:0}]
--- FAIL: TestManifestIsEmptyBeforeAnyConfirmation (0.00s)
=== RUN   TestManifestIgnoresOtherVoyages
    manifest_entries_test.go:107: V1 manifest has 3 entries, want 1: [{BookingID: ForwarderID: CargoCategory: TEU:0} {BookingID: ForwarderID: CargoCategory: TEU:0} {BookingID:BKG-1 ForwarderID:F1 CargoCategory:power_battery TEU:1}]
--- FAIL: TestManifestIgnoresOtherVoyages (0.00s)
FAIL
FAIL	arcticexpress/internal/service	0.004s
FAIL

```

stderr：

```text
(empty)
```

## 通过条件

通过标准（bugfix）：
1. 定向复现命令在修复后全部通过：
   go test -timeout=120s ./internal/service/ -run "^TestManifest(ListsOnlyConfirmedBookings|IsEmptyBeforeAnyConfirmation|IgnoresOtherVoyages)$" -count=1 -v
2. 全量回归通过：go test -timeout=120s -count=1 ./...（本仓库全量可跑，未做范围收敛）
3. go build ./... 与 go vet ./... 均为 exit 0
4. linux/amd64 与 linux/arm64 两个架构下上述命令均通过
5. 断言的是公开行为：舱单明细的条数与每条完整内容（订舱号 / 货代号 / 货物类目 / TEU 全部非空且与订舱一致），覆盖「已锁定 + 未锁定混合」「全部未锁定时为 0 条」「跨航次隔离」三种情形；断言的是明细完整内容而不只是长度
6. 不得通过修改或跳过测试、放宽断言使结果变绿

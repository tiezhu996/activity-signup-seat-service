# BUG_REPRO

## Bug 是什么
报名容量判断把已满误判为可报；报名 check-then-act 去锁产生数据竞争；批量报名成功计数去锁丢更新；统计把活动数也重复加进去。

## 如何触发
`go test -race ./...`

## 错误信息
- model.TestCanSignup 失败（满额仍可报）。
- service.TestBatchSignup 失败（超报，signed=5 期望 4），`-race` 报 DATA RACE。
- store.TestSignupRejectsWhenFull 失败（满员仍报名成功）。
- worker.TestRun 失败（总数翻倍）。

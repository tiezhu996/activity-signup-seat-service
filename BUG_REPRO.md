# BUG_REPRO

## Bug 是什么
容量判断只要配额非负就放行；报名不再校验容量且去锁；批量报名 wg.Add 放进 goroutine 且计数无锁丢更新；统计总数翻倍。

## 如何触发
`go test -race ./...`

## 错误信息
- model.TestCanSignup 失败（满额仍可报）。
- service.TestBatchSignup 失败（-race 报 DATA RACE）。
- store.TestSignupRejectsWhenFull 失败（满员仍报名成功）。
- worker.TestRun 失败（总数翻倍）。

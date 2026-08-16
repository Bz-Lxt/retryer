# retryer

对本地函数做固定间隔重试，最多 max 次，等待时响应 ctx 取消。

```go
r, _ := retryer.New(3, time.Millisecond)
err := r.Do(ctx, func() error { return nil })
n := r.Attempts()
```

演示：`go run ./cmd/retryer`。

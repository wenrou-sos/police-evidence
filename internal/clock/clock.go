// Package clock 提供可注入的时钟抽象，用于让时间相关逻辑可测试。
package clock

import "time"

// Clock 是时间来源的最小接口。
type Clock interface {
	Now() time.Time
}

// Real 返回基于系统时钟的实现。
type Real struct{}

// NewReal 构造真实时钟。
func NewReal() *Real { return &Real{} }

// Now 返回系统当前时间。
func (Real) Now() time.Time { return time.Now() }

// Fake 是用于测试的假时钟，允许手动推进时间。
type Fake struct {
	now time.Time
}

// NewFake 构造一个固定在指定时刻的假时钟。
func NewFake(t time.Time) *Fake { return &Fake{now: t} }

// Now 返回当前假时钟时刻。
func (f *Fake) Now() time.Time { return f.now }

// Advance 将假时钟向前推进指定时长。
func (f *Fake) Advance(d time.Duration) time.Time {
	f.now = f.now.Add(d)
	return f.now
}

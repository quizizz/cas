package cas

import (
	"fmt"
	"runtime"
	"sync"
	"sync/atomic"
	"time"
	"unsafe"
)

type Error struct {
	Name    string
	Message string
}

func (e *Error) Error() string {
	return e.Name + ": " + e.Message
}

func throwError(message string) {
	panic(&Error{Name: "Error", Message: message})
}

func throwTypeError(message string) {
	panic(&Error{Name: "TypeError", Message: message})
}

func throwRangeError(message string) {
	panic(&Error{Name: "RangeError", Message: message})
}

func throwAbstract(e Expr) {
	throwError("Abstract method - must override for expr: " + e.Print())
}

func Try(action func()) (err error) {
	defer func() {
		if recovered := recover(); recovered != nil {
			err = recoveredError(recovered)
		}
	}()
	action()
	return nil
}

func recoveredError(recovered interface{}) error {
	if kasError, ok := recovered.(*Error); ok {
		return kasError
	}
	if runtimeError, ok := recovered.(error); ok {
		return &Error{Name: "InternalError", Message: runtimeError.Error()}
	}
	return &Error{Name: "InternalError", Message: fmt.Sprint(recovered)}
}

const (
	maxCallDepth     = 10000
	maxFunctionDepth = 1000
	functionDepthKey = "\x00depth"
)

const (
	LimitErrorName     = "LimitError"
	limitCheckInterval = 5 * time.Millisecond
	limitMessageText   = "evaluation exceeded its time limit"
	limitShardCount    = 64
	limitIdleTicks     = 400
)

type timeLimit struct {
	started time.Time
	limit   time.Duration
}

type limitShard struct {
	sync.Mutex
	active map[uint64]*timeLimit
	_      [48]byte
}

var (
	limitShards    [limitShardCount]limitShard
	timeLimitCount atomic.Int32
	limitCheckDue  atomic.Bool
	limitTicker    struct {
		sync.Mutex
		running bool
	}
)

func goroutineID() uint64 {
	var buffer [64]byte
	written := runtime.Stack(buffer[:], false)
	id := uint64(0)
	for _, c := range buffer[len("goroutine "):written] {
		if c < '0' || c > '9' {
			break
		}
		id = id*10 + uint64(c-'0')
	}
	return id
}

func loadTimeLimit(id uint64) *timeLimit {
	shard := &limitShards[id%limitShardCount]
	shard.Lock()
	active := shard.active[id]
	shard.Unlock()
	return active
}

func storeTimeLimit(id uint64, value *timeLimit) {
	shard := &limitShards[id%limitShardCount]
	shard.Lock()
	if value == nil {
		delete(shard.active, id)
	} else {
		if shard.active == nil {
			shard.active = map[uint64]*timeLimit{}
		}
		shard.active[id] = value
	}
	shard.Unlock()
}

func startLimitTicker() {
	limitTicker.Lock()
	if !limitTicker.running {
		limitTicker.running = true
		go runLimitTicker()
	}
	limitTicker.Unlock()
}

func runLimitTicker() {
	ticker := time.NewTicker(limitCheckInterval)
	defer ticker.Stop()
	idle := 0
	for range ticker.C {
		if timeLimitCount.Load() != 0 {
			idle = 0
			limitCheckDue.Store(true)
			continue
		}
		idle++
		if idle < limitIdleTicks {
			continue
		}
		limitTicker.Lock()
		if timeLimitCount.Load() == 0 {
			limitTicker.running = false
			limitTicker.Unlock()
			return
		}
		limitTicker.Unlock()
		idle = 0
	}
}

func pollTimeLimit() {
	if limitCheckDue.Load() && limitCheckDue.CompareAndSwap(true, false) {
		checkTimeLimit()
	}
}

func checkTimeLimit() {
	active := loadTimeLimit(goroutineID())
	if active != nil && time.Since(active.started) > active.limit {
		panic(&Error{Name: LimitErrorName, Message: limitMessageText})
	}
}

func WithTimeLimit(limit time.Duration, action func()) {
	if limit <= 0 {
		action()
		return
	}
	id := goroutineID()
	current := &timeLimit{started: time.Now(), limit: limit}
	previous := loadTimeLimit(id)
	if previous != nil && previous.limit-time.Since(previous.started) < limit {
		current = previous
	}
	storeTimeLimit(id, current)
	timeLimitCount.Add(1)
	startLimitTicker()
	defer func() {
		timeLimitCount.Add(-1)
		storeTimeLimit(id, previous)
	}()
	action()
}

func CheckTimeLimit() {
	pollTimeLimit()
}

func IsLimitError(err error) bool {
	kasError, ok := err.(*Error)
	return ok && kasError.Name == LimitErrorName
}

func guardStack() {
	pollTimeLimit()
	var marker byte
	if (uint64(uintptr(unsafe.Pointer(&marker)))*0x9E3779B97F4A7C15)>>54 != 0 {
		return
	}
	checkCallDepth()
}

func checkCallDepth() {
	var pcs [1]uintptr
	if runtime.Callers(maxCallDepth, pcs[:]) > 0 {
		throwRangeError("Maximum call stack size exceeded")
	}
}

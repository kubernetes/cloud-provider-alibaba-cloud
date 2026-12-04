package dryrun

import (
	"errors"
	"fmt"
	"sync"

	"k8s.io/apimachinery/pkg/util/sets"
)

// HintError describes an operation that would be performed in dry-run mode.
type HintError struct {
	OpenAPI string
	Message string
}

func (e *HintError) Error() string {
	return fmt.Sprintf("OpenAPI: %s, Message: %s", e.OpenAPI, e.Message)
}

func IsHintError(err error) bool {
	var hint *HintError
	return errors.As(err, &hint)
}

type Instance struct {
	lock       sync.Mutex
	checkNames sets.Set[string]
	done       chan struct{}
}

var global = &Instance{
	checkNames: sets.New[string](),
	done:       make(chan struct{}),
}

func (i *Instance) RegisterDryRun(checkName string) {
	i.lock.Lock()
	defer i.lock.Unlock()
	global.checkNames.Insert(checkName)
}

func (i *Instance) Finish(checkName string) {
	i.lock.Lock()
	defer i.lock.Unlock()
	global.checkNames.Delete(checkName)
	if global.checkNames.Len() == 0 {
		close(global.done)
	}
}

func (i *Instance) Done() <-chan struct{} {
	return global.done
}

func RegisterDryRun(checkName string) {
	global.RegisterDryRun(checkName)
}

func Finish(checkName string) {
	global.Finish(checkName)
}

func Done() <-chan struct{} {
	return global.Done()
}

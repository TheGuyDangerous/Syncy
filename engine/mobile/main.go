package main

/*
#include <stdlib.h>
*/
import "C"

import (
	"encoding/json"
	"unsafe"

	"github.com/TheGuyDangerous/Syncy/engine/internal/embedded"
)

type answer struct {
	API   string `json:"api,omitempty"`
	Error string `json:"error,omitempty"`
}

//export SyncyStart
func SyncyStart(options *C.char) *C.char {
	var o embedded.Options
	var a answer
	err := json.Unmarshal([]byte(C.GoString(options)), &o)
	if err == nil {
		a.API, err = embedded.Start(o)
	}
	if err != nil {
		a.Error = err.Error()
	}
	data, _ := json.Marshal(a)
	return C.CString(string(data))
}

//export SyncyFree
func SyncyFree(text *C.char) { C.free(unsafe.Pointer(text)) }

func main() {}

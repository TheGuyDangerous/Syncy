package scanner

import (
	"io/fs"
	"os"
	"unsafe"

	"golang.org/x/sys/windows"
)

type basicInfo struct {
	created    int64
	accessed   int64
	written    int64
	changed    int64
	attributes uint32
	_          uint32
}

func changeTime(f *os.File, _ fs.FileInfo) int64 {
	var info basicInfo
	err := windows.GetFileInformationByHandleEx(windows.Handle(f.Fd()), windows.FileBasicInfo,
		(*byte)(unsafe.Pointer(&info)), uint32(unsafe.Sizeof(info)))
	if err != nil {
		return 0
	}
	return info.changed
}

package metadata

import (
	"errors"
	"fmt"
	"syscall"
	"unsafe"

	"modernc.org/libc"
	sqlite3 "modernc.org/sqlite/lib"
)

func init() {
	replaceCall("stat", func(tls *libc.TLS, path, buf uintptr) int32 {
		var st syscall.Stat_t
		return answerStat(tls, syscall.Stat(libc.GoString(path), &st), buf, &st)
	})
	replaceCall("lstat", func(tls *libc.TLS, path, buf uintptr) int32 {
		var st syscall.Stat_t
		return answerStat(tls, syscall.Lstat(libc.GoString(path), &st), buf, &st)
	})
	replaceCall("fstat", func(tls *libc.TLS, fd int32, buf uintptr) int32 {
		var st syscall.Stat_t
		return answerStat(tls, syscall.Fstat(int(fd), &st), buf, &st)
	})
	replaceCall("access", func(tls *libc.TLS, path uintptr, mode int32) int32 {
		return answer(tls, syscall.Access(libc.GoString(path), uint32(mode)))
	})
	replaceCall("unlink", func(tls *libc.TLS, path uintptr) int32 {
		return answer(tls, syscall.Unlink(libc.GoString(path)))
	})
	replaceCall("readlink", func(tls *libc.TLS, path, buf uintptr, size sqlite3.Tsize_t) sqlite3.Tssize_t {
		n, err := syscall.Readlink(libc.GoString(path), unsafe.Slice((*byte)(unsafe.Pointer(buf)), size))
		answer(tls, err)
		return sqlite3.Tssize_t(n)
	})
}

func replaceCall[F any](name string, call F) {
	tls := libc.NewTLS()
	defer tls.Close()
	text, err := libc.CString(name)
	if err != nil {
		panic(err)
	}
	defer libc.Xfree(tls, text)
	vfs := sqlite3.Xsqlite3_vfs_find(tls, 0)
	set := (*sqlite3.Tsqlite3_vfs)(unsafe.Pointer(vfs)).FxSetSystemCall
	setCall := *(*func(*libc.TLS, uintptr, uintptr, uintptr) int32)(unsafe.Pointer(&set))
	if code := setCall(tls, vfs, text, *(*uintptr)(unsafe.Pointer(&call))); code != sqlite3.SQLITE_OK {
		panic(fmt.Sprintf("metadata: cannot replace the system call %s: %d", name, code))
	}
}

func answer(tls *libc.TLS, err error) int32 {
	if err == nil {
		return 0
	}
	errno, _ := errors.AsType[syscall.Errno](err)
	*(*int32)(unsafe.Pointer(libc.X__errno_location(tls))) = int32(errno)
	return -1
}

func answerStat(tls *libc.TLS, err error, buf uintptr, st *syscall.Stat_t) int32 {
	if err == nil {
		*(*libc.Tstat)(unsafe.Pointer(buf)) = libc.Tstat{
			Fst_dev:     libc.Tdev_t(st.Dev),
			Fst_ino:     libc.Tino_t(st.Ino),
			Fst_mode:    libc.Tmode_t(st.Mode),
			Fst_nlink:   libc.Tnlink_t(st.Nlink),
			Fst_uid:     libc.Tuid_t(st.Uid),
			Fst_gid:     libc.Tgid_t(st.Gid),
			Fst_size:    libc.Toff_t(st.Size),
			Fst_blksize: libc.Tblksize_t(st.Blksize),
			Fst_blocks:  libc.Tblkcnt_t(st.Blocks),
		}
	}
	return answer(tls, err)
}

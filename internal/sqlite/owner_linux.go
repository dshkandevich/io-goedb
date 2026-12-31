package sqlite

import (
	"os"
	"path/filepath"
	"strings"
	"sync"
	"syscall"
)

type physicalID struct{ dev, ino uint64 }

var owners = struct {
	sync.Mutex
	roots map[physicalID]*ownership
}{roots: make(map[physicalID]*ownership)}

type ownership struct {
	dir, lock *os.File
	key       physicalID
	retained  any // Keeps uncertain/native lifecycle resources alive until safe release.
}

// openDirectory rejects aliases in every path component without following links.
func openDirectory(path string) (*os.File, error) { return openPath(path, true) }
func openPath(path string, private bool) (*os.File, error) {
	if !filepath.IsAbs(path) || filepath.Clean(path) != path || (path == "/" && private) {
		return nil, fail("EDB_UNSAFE_PATH")
	}
	fd, e := syscall.Open("/", syscall.O_RDONLY|syscall.O_DIRECTORY|syscall.O_CLOEXEC, 0)
	if e != nil {
		return nil, safeError(e)
	}
	for _, part := range strings.Split(strings.TrimPrefix(path, "/"), "/") {
		if part == "" {
			continue
		}
		next, err := syscall.Openat(fd, part, syscall.O_RDONLY|syscall.O_DIRECTORY|syscall.O_NOFOLLOW|syscall.O_CLOEXEC, 0)
		syscall.Close(fd)
		if err != nil {
			return nil, safeError(err)
		}
		fd = next
	}
	f := os.NewFile(uintptr(fd), "managed-directory")
	var st syscall.Stat_t
	if e = syscall.Fstat(fd, &st); e != nil || (private && (st.Uid != uint32(os.Geteuid()) || st.Mode&0777 != 0700)) {
		f.Close()
		return nil, fail("EDB_UNSAFE_PATH")
	}
	return f, nil
}

func privateFile(dir *os.File, name string, flags int) (*os.File, error) {
	fd, e := syscall.Openat(int(dir.Fd()), name, flags|syscall.O_NOFOLLOW|syscall.O_CLOEXEC|syscall.O_NONBLOCK, 0600)
	if e != nil {
		return nil, safeError(e)
	}
	f := os.NewFile(uintptr(fd), name)
	var st syscall.Stat_t
	if e = syscall.Fstat(fd, &st); e != nil || st.Mode&syscall.S_IFMT != syscall.S_IFREG || st.Mode&0777 != 0600 || st.Nlink != 1 || st.Uid != uint32(os.Geteuid()) {
		f.Close()
		return nil, fail("EDB_UNSAFE_PATH")
	}
	return f, nil
}

func own(path string, create bool) (*ownership, error) {
	// Validate the parent chain before creating the final private directory.
	if !filepath.IsAbs(path) || filepath.Clean(path) != path || path == "/" {
		return nil, fail("EDB_UNSAFE_PATH")
	}
	if create {
		// Mkdir never adopts or overwrites an existing directory. Parent links are
		// checked again by openDirectory before any child or driver access.
		parent, e := openPath(filepath.Dir(path), false)
		if e != nil {
			return nil, e
		}
		e = syscall.Mkdirat(int(parent.Fd()), filepath.Base(path), 0700)
		parent.Close()
		if e != nil {
			return nil, safeError(e)
		}
	}
	dir, e := openDirectory(path)
	if e != nil {
		return nil, e
	}
	var st syscall.Stat_t
	if e = syscall.Fstat(int(dir.Fd()), &st); e != nil {
		dir.Close()
		return nil, safeError(e)
	}
	var fs syscall.Statfs_t
	if e = syscall.Fstatfs(int(dir.Fd()), &fs); e != nil {
		dir.Close()
		return nil, safeError(e)
	}
	switch uint64(fs.Type) {
	case 0xef53, 0x58465342, 0x9123683e, 0x01021994, 0x794c7630: // ext, XFS, btrfs, tmpfs, overlayfs.
	default:
		dir.Close()
		return nil, fail("EDB_UNSUPPORTED_FILESYSTEM")
	}
	key := physicalID{uint64(st.Dev), st.Ino}
	o := &ownership{dir: dir, key: key}
	owners.Lock()
	_, duplicate := owners.roots[key]
	if !duplicate {
		owners.roots[key] = o
	}
	owners.Unlock()
	if duplicate {
		dir.Close()
		return nil, fail("EDB_OWNED")
	}
	flags := syscall.O_RDWR
	if create {
		flags |= syscall.O_CREAT | syscall.O_EXCL
	}
	o.lock, e = privateFile(dir, "owner.lock", flags)
	if e == nil {
		e = syscall.Flock(int(o.lock.Fd()), syscall.LOCK_EX|syscall.LOCK_NB)
	}
	if e != nil {
		o.release()
		return nil, fail("EDB_OWNERSHIP_UNAVAILABLE")
	}
	// Sidecars, if present, must already satisfy the same ownership policy.
	for _, name := range []string{"database.edb-wal", "database.edb-shm", "database.edb-journal"} {
		probe, err := syscall.Openat(int(dir.Fd()), name, syscall.O_RDONLY|syscall.O_NOFOLLOW|syscall.O_NONBLOCK|syscall.O_CLOEXEC, 0)
		if err == syscall.ENOENT {
			continue
		}
		if err != nil {
			o.release()
			return nil, safeError(err)
		}
		syscall.Close(probe)
		f, err := privateFile(dir, name, syscall.O_RDONLY)
		if err != nil {
			o.release()
			return nil, err
		}
		f.Close()
	}
	return o, nil
}

func (o *ownership) release() error {
	o.retained = nil
	var err error
	if o.lock != nil {
		err = o.lock.Close()
		o.lock = nil
	}
	if o.dir != nil {
		if e := o.dir.Close(); err == nil {
			err = e
		}
		o.dir = nil
	}
	owners.Lock()
	delete(owners.roots, o.key)
	owners.Unlock()
	return safeError(err)
}

// The upstream VFS creates sidecars with 0666 masked by the process umask.
// The already-validated 0700 owned directory isolates their creation. Tighten
// only files appearing inside this owned lifecycle; own rejects unsafe existing
// files first. No process-global umask or chmod of foreign files is used.
func (o *ownership) protectSidecars() error {
	for _, name := range []string{"database.edb-wal", "database.edb-shm", "database.edb-journal"} {
		fd, e := syscall.Openat(int(o.dir.Fd()), name, syscall.O_RDONLY|syscall.O_NOFOLLOW|syscall.O_NONBLOCK|syscall.O_CLOEXEC, 0)
		if e == syscall.ENOENT {
			continue
		}
		if e != nil {
			return safeError(e)
		}
		f := os.NewFile(uintptr(fd), name)
		var st syscall.Stat_t
		e = syscall.Fstat(fd, &st)
		if e != nil || st.Mode&syscall.S_IFMT != syscall.S_IFREG || st.Nlink != 1 || st.Uid != uint32(os.Geteuid()) {
			f.Close()
			return fail("EDB_UNSAFE_PATH")
		}
		e = f.Chmod(0600)
		if e == nil {
			e = syscall.Fstat(fd, &st)
			if e == nil && st.Mode&0777 != 0600 {
				e = syscall.EACCES
			}
		}
		ce := f.Close()
		if e != nil {
			return safeError(e)
		}
		if ce != nil {
			return safeError(ce)
		}
	}
	return nil
}

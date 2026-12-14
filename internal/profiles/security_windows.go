package profiles

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"
)

func defaultRoot() string {
	if local := os.Getenv("LOCALAPPDATA"); filepath.IsAbs(local) {
		return filepath.Join(local, "GravityQuota")
	}
	return ""
}

func movePrivatePath(from, to string, replace bool) error {
	source, err := windows.UTF16PtrFromString(from)
	if err != nil {
		return err
	}
	destination, err := windows.UTF16PtrFromString(to)
	if err != nil {
		return err
	}
	flags := uint32(windows.MOVEFILE_WRITE_THROUGH)
	if replace {
		flags |= windows.MOVEFILE_REPLACE_EXISTING
	}
	return windows.MoveFileEx(source, destination, flags)
}

func openPrivateRead(path string) (*os.File, error) {
	ptr, err := windows.UTF16PtrFromString(path)
	if err != nil {
		return nil, err
	}
	handle, err := windows.CreateFile(ptr, windows.GENERIC_READ,
		windows.FILE_SHARE_READ|windows.FILE_SHARE_WRITE|windows.FILE_SHARE_DELETE, nil, windows.OPEN_EXISTING,
		windows.FILE_FLAG_OPEN_REPARSE_POINT, 0)
	if err != nil {
		return nil, &os.PathError{Op: "open", Path: path, Err: err}
	}
	return os.NewFile(uintptr(handle), path), nil
}

func checkLocalDrive(root string) error {
	drive, err := windows.UTF16PtrFromString(filepath.VolumeName(root) + "\\")
	if err != nil {
		return err
	}
	if windows.GetDriveType(drive) != windows.DRIVE_FIXED {
		return errors.New("profile storage requires a local fixed drive")
	}
	var fs [32]uint16
	if err := windows.GetVolumeInformation(drive, nil, 0, nil, nil, nil, &fs[0], uint32(len(fs))); err != nil {
		return err
	}
	if !strings.EqualFold(windows.UTF16ToString(fs[:]), "NTFS") {
		return errors.New("profile storage requires NTFS")
	}
	return nil
}

func userSID() (*windows.SID, error) {
	user, err := windows.GetCurrentProcessToken().GetTokenUser()
	if err != nil {
		return nil, err
	}
	return user.User.Sid, nil
}

func tokenOwnerSID() (*windows.SID, error) {
	token := windows.GetCurrentProcessToken()
	var needed uint32
	err := windows.GetTokenInformation(token, windows.TokenOwner, nil, 0, &needed)
	if err != nil && !errors.Is(err, windows.ERROR_INSUFFICIENT_BUFFER) {
		return nil, err
	}
	if needed == 0 {
		return nil, errors.New("missing token owner")
	}
	buf := make([]byte, needed)
	if err := windows.GetTokenInformation(token, windows.TokenOwner, &buf[0], needed, &needed); err != nil {
		return nil, err
	}
	type tokenOwner struct{ Owner *windows.SID }
	sid := (*tokenOwner)(unsafe.Pointer(&buf[0])).Owner
	if sid == nil {
		return nil, errors.New("missing token owner")
	}
	copySID, err := sid.Copy()
	runtime.KeepAlive(buf)
	return copySID, err
}

// Create the private DACL together with the directory so there is no interval
// during which it inherits a wider ACL from its parent.
func createPrivateDir(path string) error {
	sid, err := userSID()
	if err != nil {
		return err
	}
	sddl := fmt.Sprintf("O:%sD:P(A;OICI;FA;;;%s)(A;OICI;FA;;;SY)", sid, sid)
	descriptor, err := windows.SecurityDescriptorFromString(sddl)
	if err != nil {
		return err
	}
	pathPtr, err := windows.UTF16PtrFromString(path)
	if err != nil {
		return err
	}
	sa := windows.SecurityAttributes{SecurityDescriptor: descriptor}
	sa.Length = uint32(unsafe.Sizeof(sa))
	return windows.CreateDirectory(pathPtr, &sa)
}

func normalPath(path string, directory bool) error {
	ptr, err := windows.UTF16PtrFromString(path)
	if err != nil {
		return err
	}
	attrs, err := windows.GetFileAttributes(ptr)
	if err != nil {
		return &os.PathError{Op: "inspect", Path: path, Err: err}
	}
	if attrs&windows.FILE_ATTRIBUTE_REPARSE_POINT != 0 ||
		(attrs&windows.FILE_ATTRIBUTE_DIRECTORY != 0) != directory {
		return fmt.Errorf("unexpected file type: %s", path)
	}
	if !directory {
		if _, err := fileInfo(path); err != nil {
			return err
		}
	}
	return nil
}

func checkACL(path string, directory, protected bool) error {
	if err := normalPath(path, directory); err != nil {
		return err
	}
	sid, err := userSID()
	if err != nil {
		return err
	}
	tokenOwner, err := tokenOwnerSID()
	if err != nil {
		return err
	}
	sd, err := windows.GetNamedSecurityInfo(path, windows.SE_FILE_OBJECT, windows.DACL_SECURITY_INFORMATION|windows.OWNER_SECURITY_INFORMATION)
	if err != nil {
		return err
	}
	owner, _, err := sd.Owner()
	if err != nil || owner == nil || (!sid.Equals(owner) && !tokenOwner.Equals(owner)) {
		return fmt.Errorf("unexpected owner for %s", path)
	}
	control, _, err := sd.Control()
	if err != nil || (protected && control&windows.SE_DACL_PROTECTED == 0) {
		return fmt.Errorf("unprotected ACL for %s", path)
	}
	dacl, _, err := sd.DACL()
	if err != nil || dacl == nil {
		return fmt.Errorf("missing ACL for %s", path)
	}
	system, err := windows.CreateWellKnownSid(windows.WinLocalSystemSid)
	if err != nil {
		return err
	}
	var allowsUser, allowsSystem bool
	for index := uint32(0); index < uint32(dacl.AceCount); index++ {
		var ace *windows.ACCESS_ALLOWED_ACE
		if err := windows.GetAce(dacl, index, &ace); err != nil {
			return err
		}
		if ace.Header.AceType != windows.ACCESS_ALLOWED_ACE_TYPE {
			return fmt.Errorf("unexpected ACE for %s", path)
		}
		aceSID := (*windows.SID)(unsafe.Pointer(&ace.SidStart))
		switch {
		case sid.Equals(aceSID):
			allowsUser = true
		case system.Equals(aceSID):
			allowsSystem = true
		default:
			return fmt.Errorf("ACL grants access to another principal: %s", path)
		}
		if directory && ace.Header.AceFlags&(windows.OBJECT_INHERIT_ACE|windows.CONTAINER_INHERIT_ACE) != windows.OBJECT_INHERIT_ACE|windows.CONTAINER_INHERIT_ACE {
			return fmt.Errorf("ACL does not protect descendants: %s", path)
		}
	}
	if !allowsUser || !allowsSystem {
		return fmt.Errorf("incomplete private ACL for %s", path)
	}
	return nil
}

func fileInfo(path string) (windows.ByHandleFileInformation, error) {
	var info windows.ByHandleFileInformation
	ptr, err := windows.UTF16PtrFromString(path)
	if err != nil {
		return info, err
	}
	file, err := windows.CreateFile(ptr, windows.FILE_READ_ATTRIBUTES,
		windows.FILE_SHARE_READ|windows.FILE_SHARE_WRITE|windows.FILE_SHARE_DELETE, nil, windows.OPEN_EXISTING,
		windows.FILE_FLAG_OPEN_REPARSE_POINT, 0)
	if err != nil {
		return info, err
	}
	defer windows.CloseHandle(file)
	if err := windows.GetFileInformationByHandle(file, &info); err != nil {
		return info, err
	}
	if info.FileAttributes&(windows.FILE_ATTRIBUTE_REPARSE_POINT|windows.FILE_ATTRIBUTE_DIRECTORY) != 0 || info.NumberOfLinks != 1 {
		return info, errors.New("unexpected type or hard links on a private file")
	}
	return info, nil
}

func sessionStamp(path string) (string, error) {
	info, err := fileInfo(path)
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("%x-%x-%x-%x-%x-%x", info.VolumeSerialNumber, info.FileIndexHigh, info.FileIndexLow,
		info.LastWriteTime.Nanoseconds(), info.FileSizeHigh, info.FileSizeLow), nil
}

func lockFile(ctx context.Context, path string) (func(), error) {
	ptr, err := windows.UTF16PtrFromString(path)
	if err != nil {
		return nil, err
	}
	file, err := windows.CreateFile(ptr, windows.GENERIC_READ|windows.GENERIC_WRITE,
		windows.FILE_SHARE_READ|windows.FILE_SHARE_WRITE, nil, windows.OPEN_ALWAYS,
		windows.FILE_ATTRIBUTE_NORMAL|windows.FILE_FLAG_OPEN_REPARSE_POINT, 0)
	if err != nil {
		return nil, err
	}
	var info windows.ByHandleFileInformation
	if err := windows.GetFileInformationByHandle(file, &info); err != nil ||
		info.FileAttributes&(windows.FILE_ATTRIBUTE_REPARSE_POINT|windows.FILE_ATTRIBUTE_DIRECTORY) != 0 || info.NumberOfLinks != 1 {
		windows.CloseHandle(file)
		return nil, fmt.Errorf("invalid profile lock file")
	}
	if err := checkACL(path, false, false); err != nil {
		_ = windows.CloseHandle(file)
		return nil, err
	}
	var offset windows.Overlapped
	tick := time.NewTicker(75 * time.Millisecond)
	defer tick.Stop()
	for ctx.Err() == nil {
		err = windows.LockFileEx(file, windows.LOCKFILE_EXCLUSIVE_LOCK|windows.LOCKFILE_FAIL_IMMEDIATELY, 0, 1, 0, &offset)
		if err == nil {
			return func() { _ = windows.CloseHandle(file) }, nil
		}
		if !errors.Is(err, windows.ERROR_LOCK_VIOLATION) {
			_ = windows.CloseHandle(file)
			return nil, err
		}
		select {
		case <-ctx.Done():
		case <-tick.C:
		}
	}
	_ = windows.CloseHandle(file)
	return nil, ctx.Err()
}

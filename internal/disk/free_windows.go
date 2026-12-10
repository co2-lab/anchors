// @anchors
//   code: FWAFR
//   ref: DSKIX

//go:build windows

package disk

import "golang.org/x/sys/windows"

// volume is the free and the total space of the volume a path lives on.
func volume(path string) (free, total int64, err error) {
	p, err := windows.UTF16PtrFromString(path)
	if err != nil {
		return 0, 0, err
	}
	var avail, tot, totFree uint64
	if err := windows.GetDiskFreeSpaceEx(p, &avail, &tot, &totFree); err != nil {
		return 0, 0, err
	}
	return int64(avail), int64(tot), nil
}

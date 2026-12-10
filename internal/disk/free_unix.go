// @anchors
//   code: FUAFR
//   ref: DSKIX

//go:build !windows

package disk

import "golang.org/x/sys/unix"

// volume is the free and the total space of the volume a path lives on.
func volume(path string) (free, total int64, err error) {
	var st unix.Statfs_t
	if err := unix.Statfs(path, &st); err != nil {
		return 0, 0, err
	}
	return int64(st.Bavail) * int64(st.Bsize), int64(st.Blocks) * int64(st.Bsize), nil
}

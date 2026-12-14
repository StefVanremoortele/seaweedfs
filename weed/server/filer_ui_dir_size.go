package weed_server

import (
	"context"
	"math"
	"time"

	"github.com/seaweedfs/seaweedfs/weed/filer"
	"github.com/seaweedfs/seaweedfs/weed/util"
)

// dirSizeBudget caps the time one listing page may spend adding up folder sizes.
const dirSizeBudget = 3 * time.Second

// dirSize adds up the sizes of all files below p. complete is false when the
// deadline passed or a listing failed, so the total is only a lower bound.
func (fs *FilerServer) dirSize(ctx context.Context, p util.FullPath, deadline time.Time) (total uint64, complete bool) {
	if time.Now().After(deadline) {
		return 0, false
	}
	var subdirs []util.FullPath
	_, err := fs.filer.StreamListDirectoryEntries(ctx, p, "", false, math.MaxInt32-1, "", "", "", func(entry *filer.Entry) (bool, error) {
		if entry.IsDirectory() {
			subdirs = append(subdirs, entry.FullPath)
		} else {
			total += entry.Size()
		}
		return !time.Now().After(deadline), nil
	})
	complete = err == nil && !time.Now().After(deadline)
	for _, d := range subdirs {
		s, ok := fs.dirSize(ctx, d, deadline)
		total += s
		complete = complete && ok
	}
	return total, complete
}

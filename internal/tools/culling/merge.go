package culling

import "time"

// mergeBursts joins adjacent Bursts into a Cluster when the pause is within window and facing signatures differ by at
// most cutoff bits.
func mergeBursts(bursts [][]Photo, window time.Duration, cutoff int) [][][]Photo {
	clusters := [][][]Photo{}
	for i, b := range bursts {
		if i > 0 && alike(bursts[i-1], b, window, cutoff) {
			last := len(clusters) - 1
			clusters[last] = append(clusters[last], b)
			continue
		}
		clusters = append(clusters, [][]Photo{b})
	}
	return clusters
}

func alike(earlier, later []Photo, window time.Duration, cutoff int) bool {
	last, first := earlier[len(earlier)-1], later[0]
	if first.CapturedAt.Sub(last.CapturedAt) > window {
		return false
	}
	d, ok := signatureDistance(last.Signature, first.Signature)
	return ok && d <= cutoff
}

package culling

import "time"

// mergeBursts groups time-ordered adjacent Bursts into Clusters. A Burst joins the previous one when the pause between
// them (last Photo to first Photo) is at most window and their facing Photos' signatures differ by at most cutoff bits.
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

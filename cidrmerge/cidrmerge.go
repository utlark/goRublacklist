package cidrmerge

import (
	"bytes"
	"net"
	"sort"
)

func Merge(cidrList []net.IPNet, MaxCidrSubRange int) []net.IPNet {
	sort.Slice(cidrList, func(i, j int) bool {
		return bytes.Compare(cidrList[i].IP, cidrList[j].IP) < 0
	})

	merged := true
	for merged {
		merged = false
		result := make([]net.IPNet, 0, len(cidrList))
		for i := 1; i < len(cidrList); i++ {
			mergedCidr := mergeTwo(cidrList[i-1], cidrList[i], MaxCidrSubRange)
			if mergedCidr.IP != nil && mergedCidr.Mask != nil {
				i++
				merged = true
				result = append(result, mergedCidr)
				if i == len(cidrList)-1 {
					result = append(result, cidrList[i])
				}
			} else {
				result = append(result, cidrList[i-1])
				if i == len(cidrList)-1 {
					result = append(result, cidrList[i])
				}
			}
		}
		cidrList = result
	}
	return cidrList
}

func mergeTwo(a, b net.IPNet, m int) net.IPNet {
	ones, bits := findSmallestMask(a.Mask, b.Mask).Size()
	for ml := ones; ml >= m; ml-- {
		newMask := net.CIDRMask(ml, bits)
		a = net.IPNet{IP: a.IP.Mask(newMask), Mask: newMask}
		b = net.IPNet{IP: b.IP.Mask(newMask), Mask: newMask}
		if a.IP.Equal(b.IP) {
			return a
		}
	}

	return net.IPNet{IP: nil, Mask: nil}
}

func findSmallestMask(maskA, maskB net.IPMask) net.IPMask {
	sizeA, _ := maskA.Size()
	sizeB, _ := maskB.Size()

	if sizeA < sizeB {
		return maskA
	}

	return maskB
}

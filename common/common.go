package common

import (
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/netip"
	"regexp"
	"sort"
	"strings"
)

type Data struct {
	GeoIpv4   []net.IPNet
	GeoIpv6   []net.IPNet
	GeoDomain []string
}

func Download(url string) (io.ReadCloser, error) {
	response, err := http.Get(url)
	if err != nil {
		return nil, fmt.Errorf("HTTP request error: %w", err)
	}

	if response.StatusCode != http.StatusOK {
		if err = response.Body.Close(); err != nil {
			return nil, fmt.Errorf("closing response error: %w", err)
		}
		return nil, errors.New(fmt.Sprintf("HTTP request error. Status code: %d", response.StatusCode))
	}

	return response.Body, nil
}

func ParseCidr(s string) (*net.IPNet, error) {
	var err error
	var result *net.IPNet

	if strings.Contains(s, "/") {
		if _, result, err = net.ParseCIDR(s); err != nil {
			return nil, fmt.Errorf("CIDR parse error: %w", err)
		}
	} else {
		parsedAddr, parseErr := netip.ParseAddr(s)
		if parseErr != nil {
			return nil, fmt.Errorf("addr parse error: %w", parseErr)
		}

		var maskBits int
		if parsedAddr.Is4() {
			maskBits = 32
		} else if parsedAddr.Is6() {
			maskBits = 128
		} else {
			return nil, fmt.Errorf("get mask error: %w", parseErr)
		}

		result = &net.IPNet{IP: parsedAddr.AsSlice(), Mask: net.CIDRMask(maskBits, maskBits)}
	}
	return result, nil
}

func SortIpOrDomain(d *Data) *Data {
	domainList := make([]string, 0, len(d.GeoDomain))

	for _, domain := range d.GeoDomain {
		if parsedCIDR, err := ParseCidr(domain); err == nil {
			if _, bites := parsedCIDR.Mask.Size(); bites == 32 {
				d.GeoIpv4 = append(d.GeoIpv4, *parsedCIDR)
			} else {
				d.GeoIpv6 = append(d.GeoIpv6, *parsedCIDR)
			}
		} else {
			domain = strings.TrimPrefix(domain, "*.")
			domain = strings.TrimPrefix(domain, "www.")
			domainList = append(domainList, domain)
		}
	}
	d.GeoDomain = domainList
	return d
}

func DeleteCyrillicDomains(l []string) []string {
	result := make([]string, 0, len(l))
	cyrillicRegex := regexp.MustCompile("\\p{Cyrillic}")

	for _, domain := range l {
		if !cyrillicRegex.MatchString(domain) {
			result = append(result, domain)
		}
	}
	return result
}

func DeleteDuplicates(l []string) []string {
	result := make([]string, 0, len(l))

	previous := ""
	sort.Strings(l)
	for _, domain := range l {
		if domain != previous {
			result = append(result, domain)
			previous = domain
		}
	}
	sort.Strings(result)
	return result
}

package antifilter

import (
	"bufio"
	"fmt"
	"rublacklist/common"
	"strings"
)

const IpListDownloadURL = "https://antifilter.download/list/ip.lst"
const IpResolveDownloadURL = "https://antifilter.download/list/ipresolve.lst"
const SubnetDownloadURL = "https://antifilter.download/list/subnet.lst"
const DomainsDownloadURL = "https://antifilter.download/list/domains.lst"

const CommunityIpListDownloadURL = "https://community.antifilter.download/list/community.lst"
const CommunityDomainsDownloadURL = "https://community.antifilter.download/list/domains.lst"

func GetInBlock() (*common.Data, error) {
	result, err := parseData([]string{
		IpListDownloadURL,
		IpResolveDownloadURL,
		SubnetDownloadURL,
		DomainsDownloadURL,
	}, &common.Data{})

	if err != nil {
		return nil, err
	}
	return common.SortIpOrDomain(result), nil
}

func GetForBlock() (*common.Data, error) {
	result, err := parseData([]string{
		CommunityIpListDownloadURL,
		CommunityDomainsDownloadURL,
	}, &common.Data{})

	if err != nil {
		return nil, err
	}
	return common.SortIpOrDomain(result), nil
}

func parseData(urls []string, d *common.Data) (*common.Data, error) {
	for _, url := range urls {
		bodyReader, err := common.Download(url)
		if err != nil {
			return nil, err
		}

		for scanner := bufio.NewScanner(bodyReader); scanner.Scan(); {
			if strings.Contains(url, "domains") {
				if parsedDomain := scanner.Text(); len(parsedDomain) > 1 {
					d.GeoDomain = append(d.GeoDomain, parsedDomain)
				}
			} else {
				if parsedCIDR, parseErr := common.ParseCidr(scanner.Text()); parseErr == nil {
					if _, bites := parsedCIDR.Mask.Size(); bites == 32 {
						d.GeoIpv4 = append(d.GeoIpv4, *parsedCIDR)
					} else {
						d.GeoIpv6 = append(d.GeoIpv6, *parsedCIDR)
					}
				} else {
					return nil, parseErr
				}
			}
		}
		if err = bodyReader.Close(); err != nil {
			return nil, fmt.Errorf("closing reader error: %w", err)
		}
	}
	return d, nil
}

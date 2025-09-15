package antizapret

import (
	"bufio"
	"compress/gzip"
	"encoding/csv"
	"fmt"
	"io"
	"rublacklist/common"
	"strings"

	"golang.org/x/text/encoding/charmap"
)

const DefaultDownloadURL = "https://raw.githubusercontent.com/zapret-info/z-i/master/dump.csv.gz"

func GetInBlock() (*common.Data, error) {
	result := &common.Data{}

	bodyReader, err := common.Download(DefaultDownloadURL)
	if err != nil {
		return nil, err
	}
	defer func(body io.ReadCloser) {
		if closeErr := body.Close(); closeErr != nil {
			fmt.Println("reader closing error:", closeErr)
		}
	}(bodyReader)

	gzReader, err := gzip.NewReader(bodyReader)
	if err != nil {
		return nil, fmt.Errorf("gzip reader error: %w", err)
	}
	defer func() {
		if closeErr := gzReader.Close(); closeErr != nil {
			fmt.Println("gzip reader closing error:", closeErr)
		}
	}()

	bufReader := bufio.NewReader(gzReader)
	_, err = bufReader.ReadString('\n')
	if err != nil {
		return nil, fmt.Errorf("skip first line error: %w", err)
	}

	reader := csv.NewReader(charmap.Windows1251.NewDecoder().Reader(gzReader))
	reader.Comma = ';'

	for {
		if rec, readErr := reader.Read(); readErr == io.EOF {
			break
		} else if readErr == nil {
			if len(rec) == 1 {
				reader.FieldsPerRecord = 6
				continue
			}

			for _, ipStr := range strings.Split(rec[0], "|") {
				if len(ipStr) > 1 {
					if parsedCIDR, parseErr := common.ParseCidr(ipStr); parseErr == nil {
						if _, bites := parsedCIDR.Mask.Size(); bites == 32 {
							result.GeoIpv4 = append(result.GeoIpv4, *parsedCIDR)
						} else {
							result.GeoIpv6 = append(result.GeoIpv6, *parsedCIDR)
						}
					} else {
						return nil, parseErr
					}
				}
			}

			if len(rec[1]) > 1 {
				result.GeoDomain = append(result.GeoDomain, rec[1])
			}
		} else {
			return nil, fmt.Errorf("csv parse error: %w", readErr)
		}
	}
	return common.SortIpOrDomain(result), nil
}

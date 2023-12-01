package roskomsvoboda

import (
	"encoding/json"
	"fmt"
	"io"
	"regexp"
	"rublacklist/common"
)

const IpListDownloadURL = "https://reestr.rublacklist.net/api/v3/ips/"
const DomainListDownloadURL = "https://reestr.rublacklist.net/api/v3/domains/"
const DomainDpiListDownloadURL = "https://reestr.rublacklist.net/api/v3/dpi/"

const RegistryDownloadURL = "https://reestr.rublacklist.net/api/v3/snapshot/"

const ReverseDomainDownloadURL = "https://raw.githubusercontent.com/roskomsvoboda/ctconf/master/reverse-restrictions/ru/sites.json"

func GetInBlock(doRegistryParse bool) (*common.Data, error) {
	var err error
	result := &common.Data{}
	if doRegistryParse {
		if result, err = parseRegistry(); err != nil {
			return nil, fmt.Errorf("registry parse error: %w", err)
		}
	}

	domains, err := parseByRegex(DomainListDownloadURL)
	if err != nil {
		return nil, fmt.Errorf("domains parse error: %w", err)
	}
	result.GeoDomain = append(result.GeoDomain, domains...)

	dpiDomains, err := parseDpiDomains()
	if err != nil {
		return nil, fmt.Errorf("DPI domains parse error: %w", err)
	}
	result.GeoDomain = append(result.GeoDomain, dpiDomains...)

	ips, err := parseByRegex(IpListDownloadURL)
	if err != nil {
		return nil, fmt.Errorf("IP list parse error: %w", err)
	}
	for _, ipStr := range ips {
		if ipStr != "" {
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
	return common.SortIpOrDomain(result), nil
}

func GetForBlock() (*common.Data, error) {
	reverseDomains, err := parseByRegex(ReverseDomainDownloadURL)
	if err != nil {
		return nil, fmt.Errorf("reverse domains parse error: %w", err)
	}
	return common.SortIpOrDomain(&common.Data{GeoIpv4: nil, GeoIpv6: nil, GeoDomain: reverseDomains}), nil
}

func parseDpiDomains() ([]string, error) {
	var result []string

	bodyReader, err := common.Download(DomainDpiListDownloadURL)
	defer func(body io.ReadCloser) {
		if closeErr := body.Close(); closeErr != nil {
			fmt.Println("reader closing error:", closeErr)
			return
		}
	}(bodyReader)

	if err != nil {
		return nil, err
	}

	var jsonData []map[string]interface{}
	decoder := json.NewDecoder(bodyReader)
	if decodeErr := decoder.Decode(&jsonData); decodeErr != nil {
		return nil, fmt.Errorf("JSON decoding error: %w", decodeErr)
	}

	//jsonBytes, err := io.ReadAll(bodyReader)
	//if err != nil {
	//	return nil, fmt.Errorf("JSON reading error: %w", err)
	//}
	//
	//var jsonData []map[string]interface{}
	//if marshalErr := json.Unmarshal(jsonBytes, &jsonData); marshalErr != nil {
	//	return nil, fmt.Errorf("JSON unmarshalling error: %w", marshalErr)
	//}

	for _, site := range jsonData {
		domains, ok := site["domains"].([]interface{})
		if !ok {
			return nil, fmt.Errorf("extracting domains error")
		}
		for _, domainInterface := range domains {
			if domain, ok := domainInterface.(string); !ok {
				return nil, fmt.Errorf("extracting domainInterface error")
			} else if domain != "" {
				result = append(result, domain)
			}
		}
	}
	return result, nil
}

func parseByRegex(url string) ([]string, error) {
	var result []string

	bodyReader, err := common.Download(url)
	defer func(body io.ReadCloser) {
		if closeErr := body.Close(); closeErr != nil {
			fmt.Println("reader closing error:", closeErr)
			return
		}
	}(bodyReader)

	if err != nil {
		return nil, err
	}

	jsonBytes, err := io.ReadAll(bodyReader)
	if err != nil {
		return nil, fmt.Errorf("JSON reading error: %w", err)
	}

	for _, match := range regexp.MustCompile(`"([^"]+)"`).FindAllStringSubmatch(string(jsonBytes), -1) {
		if len(match) > 1 {
			result = append(result, match[1])
		}
	}
	return result, nil
}

func parseRegistry() (*common.Data, error) {
	result := &common.Data{}

	bodyReader, err := common.Download(RegistryDownloadURL)
	defer func(body io.ReadCloser) {
		if closeErr := body.Close(); closeErr != nil {
			fmt.Println("reader closing error:", closeErr)
			return
		}
	}(bodyReader)

	if err != nil {
		return nil, err
	}

	var jsonData map[string]interface{}
	decoder := json.NewDecoder(bodyReader)
	if decodeErr := decoder.Decode(&jsonData); decodeErr != nil {
		return nil, fmt.Errorf("JSON decoding error: %w", decodeErr)
	}

	//jsonBytes, err := io.ReadAll(bodyReader)
	//if err != nil {
	//	return nil, fmt.Errorf("JSON reading error: %w", err)
	//}

	//var jsonData map[string]interface{}
	//if marshalErr := json.Unmarshal(jsonBytes, &jsonData); marshalErr != nil {
	//	return nil, fmt.Errorf("JSON unmarshalling error: %w", marshalErr)
	//}

	for _, root := range jsonData {
		for _, node := range root.([]interface{}) {
			record := node.(map[string]interface{})
			domains, domainsExist := record["domains"].([]interface{})
			ips, ipsExist := record["ips"].([]interface{})

			if domainsExist {
				for _, domainInterface := range domains {
					if domain, _ := domainInterface.(string); domain != "" {
						result.GeoDomain = append(result.GeoDomain, domain)
					}
				}
			} else {
				return nil, fmt.Errorf("domains not found")
			}

			if ipsExist {
				for _, ip := range ips {
					str, _ := ip.(string)
					if parsedCIDR, parseErr := common.ParseCidr(str); parseErr == nil {
						_, bites := parsedCIDR.Mask.Size()
						if bites == 32 {
							result.GeoIpv4 = append(result.GeoIpv4, *parsedCIDR)
						} else {
							result.GeoIpv6 = append(result.GeoIpv6, *parsedCIDR)
						}
					} else {
						return nil, parseErr
					}
				}
			} else {
				return nil, fmt.Errorf("IPs not found")
			}
		}
	}
	return result, nil
}

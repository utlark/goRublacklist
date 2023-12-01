package main

import (
	"bufio"
	"fmt"
	"net"
	"os"
	"rublacklist/antifilter"
	"rublacklist/antizapret"
	"rublacklist/cidrmerge"
	"rublacklist/common"
	"rublacklist/roskomsvoboda"
)

const inIPsV4Path = "/home/dash/Downloads/inV4.txt"
const inIPsV6Path = "/home/dash/Downloads/inV6.txt"
const inDomainsPath = "/home/dash/Downloads/inDomain.txt"

const forIPsV4Path = "/home/dash/Downloads/forV4.txt"
const forIPsV6Path = "/home/dash/Downloads/forV6.txt"
const forDomainsPath = "/home/dash/Downloads/forDomain.txt"

func main() {
	if err := saveInBlock(false); err != nil {
		fmt.Println("Error:", err)
		return
	}
	if err := saveForBlock(); err != nil {
		fmt.Println("Error:", err)
		return
	}
}

func saveToFile(filename string, data []string) error {
	if len(data) <= 0 {
		return nil
	}

	outputFile, err := os.Create(filename)
	if err != nil {
		return err
	}
	defer func(outputFile *os.File) {
		if closingErr := outputFile.Close(); closingErr != nil {
			fmt.Println("Error:", closingErr)
		}
	}(outputFile)

	writer := bufio.NewWriter(outputFile)
	for _, item := range data {
		if _, writingErr := writer.WriteString(item + "\n"); writingErr != nil {
			return writingErr
		}
	}

	if flushErr := writer.Flush(); flushErr != nil {
		return flushErr
	}
	return nil
}

func toStrings(ipNets []net.IPNet) []string {
	result := make([]string, len(ipNets))
	for i, ipNet := range ipNets {
		result[i] = ipNet.String()
	}
	return result
}

func saveInBlock(doRegistryParse bool) error {
	tabooIn, err := antizapret.GetInBlock()
	if err != nil {
		return err
	}
	filterIn, err := antifilter.GetInBlock()
	if err != nil {
		return err
	}
	freedomIn, err := roskomsvoboda.GetInBlock(doRegistryParse)
	if err != nil {
		return err
	}

	inIpV4 := make([]net.IPNet, 0, len(tabooIn.GeoIpv4)+len(filterIn.GeoIpv4)+len(freedomIn.GeoIpv4))
	inIpV4 = append(inIpV4, tabooIn.GeoIpv4...)
	inIpV4 = append(inIpV4, filterIn.GeoIpv4...)
	inIpV4 = append(inIpV4, freedomIn.GeoIpv4...)
	inIpV4 = cidrmerge.Merge(inIpV4, 19)

	inIpV6 := make([]net.IPNet, 0, len(tabooIn.GeoIpv6)+len(filterIn.GeoIpv6)+len(freedomIn.GeoIpv6))
	inIpV6 = append(inIpV6, tabooIn.GeoIpv6...)
	inIpV6 = append(inIpV6, filterIn.GeoIpv6...)
	inIpV6 = append(inIpV6, freedomIn.GeoIpv6...)
	inIpV6 = cidrmerge.Merge(inIpV6, 4*19)

	inDomains := make([]string, 0, len(tabooIn.GeoDomain)+len(filterIn.GeoDomain)+len(freedomIn.GeoDomain))
	inDomains = append(inDomains, tabooIn.GeoDomain...)
	inDomains = append(inDomains, filterIn.GeoDomain...)
	inDomains = append(inDomains, freedomIn.GeoDomain...)
	inDomains = common.DeleteCyrillicDomains(inDomains)
	inDomains = common.DeleteDuplicates(inDomains)

	if err = saveToFile(inIPsV4Path, toStrings(inIpV4)); err != nil {
		return err
	}
	if err = saveToFile(inIPsV6Path, toStrings(inIpV6)); err != nil {
		return err
	}
	if err = saveToFile(inDomainsPath, inDomains); err != nil {
		return err
	}

	return nil
}

func saveForBlock() error {
	filterFor, err := antifilter.GetForBlock()
	if err != nil {
		return err
	}
	freedomFor, err := roskomsvoboda.GetForBlock()
	if err != nil {
		return err
	}

	forIpV4 := make([]net.IPNet, 0, len(filterFor.GeoIpv4)+len(freedomFor.GeoIpv4))
	forIpV4 = append(forIpV4, filterFor.GeoIpv4...)
	forIpV4 = append(forIpV4, freedomFor.GeoIpv4...)
	forIpV4 = cidrmerge.Merge(forIpV4, 19)

	forIpV6 := make([]net.IPNet, 0, len(filterFor.GeoIpv6)+len(freedomFor.GeoIpv6))
	forIpV6 = append(forIpV6, filterFor.GeoIpv6...)
	forIpV6 = append(forIpV6, freedomFor.GeoIpv6...)
	forIpV6 = cidrmerge.Merge(forIpV6, 4*19)

	forDomains := make([]string, 0, len(filterFor.GeoDomain)+len(freedomFor.GeoDomain))
	forDomains = append(forDomains, filterFor.GeoDomain...)
	forDomains = append(forDomains, freedomFor.GeoDomain...)
	forDomains = common.DeleteCyrillicDomains(forDomains)
	forDomains = common.DeleteDuplicates(forDomains)

	if err = saveToFile(forIPsV4Path, toStrings(forIpV4)); err != nil {
		return err
	}
	if err = saveToFile(forIPsV6Path, toStrings(forIpV6)); err != nil {
		return err
	}
	if err = saveToFile(forDomainsPath, forDomains); err != nil {
		return err
	}

	return nil
}

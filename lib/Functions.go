package lib

import (
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net/http"
	"net/http/httputil"
	"os"
	"regexp"
	"strconv"
	"strings"
	"time"

	"crypto/tls"
)

// check logs and exits if an error occurs
func check(e error) {
	if e != nil {
		log.Fatalf("%s", e)
	}
}

func strToBool(str string) bool {
	b, err := strconv.ParseBool(str)
	check(err)
	return b
}

func strToMap(input string) map[string]int {
	m := make(map[string]int)
	for _, v := range strings.Split(input, ",") {
		trimmedV := strings.ToLower(strings.TrimSpace(v))
		m[trimmedV] = 1
	}
	return m
}

func strToSlice(input string) []string {
	inputSlice := strings.Split(input, ",")
	for i, v := range inputSlice {
		inputSlice[i] = strings.ToLower(strings.TrimSpace(v))
	}
	return inputSlice
}

// pathMatch returns true if any pattern matches
func pathMatch(matches []string, path string) bool {
	for _, v := range matches {
		matched, _ := regexp.MatchString(v, path)
		if matched {
			return true
		}
	}
	return false
}

func createNewHttpReq(url string, key string) *http.Request {
	req, err := http.NewRequest("GET", url, nil)
	check(err)
	req.SetBasicAuth("u", key)
	return req
}

func getJson(c *http.Client, req *http.Request, debug bool, insecure bool, target interface{}) error {
	log.Println("GET " + req.URL.String())

	if debug {
		requestDump, err := httputil.DumpRequest(req, true)
		if err != nil {
			fmt.Println(err)
		}
		fmt.Println(string(requestDump))
	}

	if insecure {
		http.DefaultTransport.(*http.Transport).TLSClientConfig = &tls.Config{InsecureSkipVerify: true}
	}

	r, err := c.Do(req)

	if err != nil {
		return err
	}

	if debug {
		responseDump, err := httputil.DumpResponse(r, true)
		if err != nil {
			fmt.Println(err)
		}
		fmt.Println(string(responseDump))
	}

	if r.StatusCode == http.StatusUnauthorized {
		return errors.New("Unauthorized request to service")
	} else if r.StatusCode == http.StatusForbidden {
		return errors.New("Forbidden request to service")
	} else if r.StatusCode == http.StatusNotFound {
		return errors.New("Resource not found (404) received from service")
	} else if r.StatusCode != 200 {
		return errors.New(fmt.Sprintf("Unknown HTTP error (%d) received from service", r.StatusCode))
	}

	defer r.Body.Close()

	return json.NewDecoder(r.Body).Decode(target)
}

// readConfig reads in configuration items
func readConfig(file string) wConfig {
	var c = wConfig{}
	_, err := os.Stat(file)
	if err == nil {
		f, _ := os.Open(file)
		defer f.Close()
		decoder := json.NewDecoder(f)
		err := decoder.Decode(&c)
		check(err)
	} else {
		if !os.IsNotExist(err) {
			log.Fatalf("Unable to read %s: %s\n", file, err)
		}
	}
	return c
}
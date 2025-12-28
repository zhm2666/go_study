package main

import (
	"fmt"
	"gin/course"
	"google.golang.org/protobuf/proto"
	"io"
	"log"
	"net/http"
	"net/url"
	"strings"
)

func main() {
	uri := "http://localhost:8080/api/v1/course"
	method := "POST"
	v := url.Values{}
	v.Add("name", "golang云原生")
	v.Add("teacher", "nick")
	v.Add("duration", "200")
	payload := strings.NewReader(v.Encode())

	client := &http.Client{}
	req, err := http.NewRequest(method, uri, payload)
	if err != nil {
		log.Println(err)
		return
	}
	req.Header.Add("access_token", "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJuYW1lIjoibmljayIsImFnZSI6MTgsImdlbmRlciI6MSwiZXhwIjoxNjc2ODAyMTU0LCJuYmYiOjE2NzY3OTg1NTQsImlhdCI6MTY3Njc5ODU1NH0.nH-5S4o5rLpwMciEghtcOSQei8LWMHptncexz6KSeUc")
	req.Header.Add("Content-Type", "application/x-www-form-urlencoded")

	res, err := client.Do(req)
	if err != nil {
		log.Println(err)
		return
	}
	defer res.Body.Close()

	body, err := io.ReadAll(res.Body)
	if err != nil {
		log.Println(err)
		return
	}
	out := &course.AddCourseResponse{}
	err = proto.Unmarshal(body, out)
	fmt.Println(out, err)
}

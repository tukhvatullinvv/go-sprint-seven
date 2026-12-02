package main

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestCafeNegative(t *testing.T) {
	handler := http.HandlerFunc(mainHandle)

	requests := []struct {
		request string
		status  int
		message string
	}{
		{"/cafe", http.StatusBadRequest, "unknown city"},
		{"/cafe?city=omsk", http.StatusBadRequest, "unknown city"},
		{"/cafe?city=tula&count=na", http.StatusBadRequest, "incorrect count"},
	}
	for _, v := range requests {
		response := httptest.NewRecorder()
		req := httptest.NewRequest("GET", v.request, nil)
		handler.ServeHTTP(response, req)

		assert.Equal(t, v.status, response.Code)
		assert.Equal(t, v.message, strings.TrimSpace(response.Body.String()))
	}
}

func TestCafeWhenOk(t *testing.T) {
	handler := http.HandlerFunc(mainHandle)

	requests := []string{
		"/cafe?count=2&city=moscow",
		"/cafe?city=tula",
		"/cafe?city=moscow&search=ложка",
	}
	for _, v := range requests {
		response := httptest.NewRecorder()
		req := httptest.NewRequest("GET", v, nil)

		handler.ServeHTTP(response, req)

		assert.Equal(t, http.StatusOK, response.Code)
	}
}
func TestCafeCount(t *testing.T) {
	handler := http.HandlerFunc(mainHandle)
	requests := []struct {
		count int
		want  int
	}{
		{count: 0, want: 0},
		{count: 1, want: 1},
		{count: 2, want: 2},
		{count: 100, want: min(len(cafeList["moscow"]), 100)},
	}
	for _, v := range requests {
		req := httptest.NewRequest("GET", fmt.Sprintf("/cafe?city=moscow&count=%d", v.count), nil)
		response := httptest.NewRecorder()
		handler.ServeHTTP(response, req)

		bodyString := strings.TrimSpace(response.Body.String())

		var sliceString []string
		if bodyString == "" {
			sliceString = []string{}
		} else {
			sliceString = strings.Split(bodyString, ",")
		}

		countResp := len(sliceString)
		require.Equal(t, v.want, countResp)

	}
}
func TestCafeSearch(t *testing.T) {
	handler := http.HandlerFunc(mainHandle)
	requests := []struct {
		search    string
		wantCount int
	}{
		{search: "фасоль", wantCount: 0},
		{search: "кофе", wantCount: 2},
		{search: "вилка", wantCount: 1},
	}
	for _, v := range requests {
		req := httptest.NewRequest("GET", fmt.Sprintf("/cafe?city=moscow&search=%s", v.search), nil)
		response := httptest.NewRecorder()
		handler.ServeHTTP(response, req)

		bodyString := strings.TrimSpace(response.Body.String())

		var sliceString []string
		if bodyString == "" {
			sliceString = []string{}
		} else {
			stringLow := strings.ToLower(bodyString)
			if !strings.Contains(stringLow, v.search) {
				t.Errorf("incorrect search response: %s", stringLow)
			}
			sliceString = strings.Split(bodyString, ",")
		}

		countResp := len(sliceString)
		require.Equal(t, v.wantCount, countResp)
	}
}

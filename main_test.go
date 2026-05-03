package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"strconv"

	"github.com/stretchr/testify/assert"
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
        count int   // передаваемое значение count
        want  int   // ожидаемое количество кафе в ответе
    }{
        {0, 0},
		{1, 1},
		{2, 2},
		{100, min(100, len(cafeList["moscow"]))},
    }

	for _, v := range requests{
		response := httptest.NewRecorder()
		req := httptest.NewRequest("GET", "/cafe?count="+strconv.Itoa(v.count)+"&city=moscow", nil) //В поле для адреса нужно использовать переменную count

		handler.ServeHTTP(response, req)
		assert.Equal(t, http.StatusOK, response.Code)

		clearResp := strings.TrimSpace(response.Body.String())

		respSep := strings.Split(clearResp, ",")

		var lenResp int
		
		if len(clearResp) == 0{
			lenResp = 0
		} else {
			lenResp = len(respSep)
		}

		assert.Equal(t, v.want, lenResp)
	}

}

func TestCafeSearch(t *testing.T) { 
	handler := http.HandlerFunc(mainHandle)

	requests := []struct {
        search    string   // передаваемое значение search 
        wantCount int      // ожидаемое количество кафе в ответе
    }{
        {"фасоль", 0},
		{"кофе", 2},
		{"вилка", 1},
    } 

	for _, v := range requests{
		response := httptest.NewRecorder()
		req := httptest.NewRequest("GET", "/cafe?search="+v.search+"&city=moscow", nil) //добавить ссылку

		handler.ServeHTTP(response, req)
		assert.Equal(t, http.StatusOK, response.Code)

		clearResp := strings.TrimSpace(response.Body.String())

		respSep := strings.Split(clearResp, ",")
		
		var lenResp int
		
		if clearResp == ""{
			lenResp = 0
		} else {
			lenResp = len(respSep)
		}
		assert.Equal(t, v.wantCount, lenResp)

		if v.wantCount > 0 {
			lowResp := strings.ToLower(clearResp)
			lowSearch := strings.ToLower(v.search)
			find := strings.Contains(lowResp, lowSearch)
			assert.True(t, find, "We need to find the string")
		}
	}
}

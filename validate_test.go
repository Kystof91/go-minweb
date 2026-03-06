package web

import (
	"bytes"
	"net/http"
	"testing"
)

func TestValidateStruct_Required(t *testing.T) {
	type T struct {
		Name string `web:"required"`
	}
	var v T
	err := ValidateStruct(&v)
	if err == nil {
		t.Fatal("expected error for empty Name")
	}
	errs, ok := err.(ValidationErrors)
	if !ok || len(errs) != 1 {
		t.Errorf("expected one ValidationError, got %v", err)
	}
	v.Name = "x"
	err = ValidateStruct(&v)
	if err != nil {
		t.Errorf("no error expected when set: %v", err)
	}
}

func TestValidateStruct_MinMax(t *testing.T) {
	type T struct {
		N int `web:"min=1,max=10"`
	}
	var v T
	if err := ValidateStruct(&v); err == nil {
		t.Error("N=0 should fail min=1")
	}
	v.N = 5
	if err := ValidateStruct(&v); err != nil {
		t.Errorf("N=5 should pass: %v", err)
	}
	v.N = 11
	if err := ValidateStruct(&v); err == nil {
		t.Error("N=11 should fail max=10")
	}
}

func TestValidateStruct_MinlenMaxlen(t *testing.T) {
	type T struct {
		S string `web:"minlen=2,maxlen=5"`
	}
	var v T
	v.S = "a"
	if err := ValidateStruct(&v); err == nil {
		t.Error("len 1 should fail minlen=2")
	}
	v.S = "abc"
	if err := ValidateStruct(&v); err != nil {
		t.Errorf("len 3 should pass: %v", err)
	}
	v.S = "abcdef"
	if err := ValidateStruct(&v); err == nil {
		t.Error("len 6 should fail maxlen=5")
	}
}

func TestValidateStruct_NoTag(t *testing.T) {
	type T struct {
		X string
	}
	var v T
	if err := ValidateStruct(&v); err != nil {
		t.Errorf("field without web tag should be ignored: %v", err)
	}
}

func TestBindJSON_Valid(t *testing.T) {
	type T struct {
		Name string `json:"name" web:"required"`
	}
	body := bytes.NewReader([]byte(`{"name":"alice"}`))
	req, _ := http.NewRequest(http.MethodPost, "/", body)
	var v T
	if err := BindJSON(req, &v); err != nil {
		t.Fatalf("BindJSON: %v", err)
	}
	if v.Name != "alice" {
		t.Errorf("Name = %q, want alice", v.Name)
	}
}

func TestBindJSON_InvalidJSON(t *testing.T) {
	type T struct {
		Name string `json:"name" web:"required"`
	}
	body := bytes.NewReader([]byte(`{invalid`))
	req, _ := http.NewRequest(http.MethodPost, "/", body)
	var v T
	if err := BindJSON(req, &v); err == nil {
		t.Fatal("expected error for invalid JSON")
	}
}

func TestBindJSON_ValidationFail(t *testing.T) {
	type T struct {
		Name string `json:"name" web:"required"`
	}
	body := bytes.NewReader([]byte(`{}`))
	req, _ := http.NewRequest(http.MethodPost, "/", body)
	var v T
	err := BindJSON(req, &v)
	if err == nil {
		t.Fatal("expected validation error")
	}
	if _, ok := err.(ValidationErrors); !ok {
		t.Errorf("expected ValidationErrors, got %T", err)
	}
}

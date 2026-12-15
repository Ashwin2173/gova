package gova

import (
	"encoding/json"
	"os"
	"testing"
)

func TestParser(t *testing.T) {
	file, err := os.ReadFile("exampleClass/Index.class")
	if err != nil {
		t.Fatalf("Failed to open test Index.class file: %v", err)
	}
	p, err := New(file).Parse()
	if err != nil {
		t.Fatalf("Parser Failed: %v", err)
	}
	classInfo, _ := json.Marshal(p)
	expected := `{"AccessFlags":32,"Name":"Index","SuperClass":"java/lang/Object",` +
		`"Fields":[{"AccessFlags":10,"Name":"PI","Type":"F"}],"Interface":[],` +
		`"Methods":[{"AccessFlags":0,"Name":"\u003cinit\u003e","Descriptor":"()V"},` +
		`{"AccessFlags":9,"Name":"main","Descriptor":"([Ljava/lang/String;)V"},` +
		`{"AccessFlags":8,"Name":"\u003cclinit\u003e","Descriptor":"()V"}]}`
	if string(classInfo) != expected {
		t.Errorf("Failed with response: %v", string(classInfo))
	}
}

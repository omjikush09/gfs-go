package master

import (
	"fmt"
	"testing"
)

func TestAddFile(t *testing.T) {
	testMetadata := metadata{file: "testfile"}
	namespace := namespace{namespaceType: Directory, children: make(map[string]*namespace)}
	filePath := "test/test/abc/text.me"
	err := namespace.AddFile(filePath, &testMetadata)
	if err != nil {
		t.Fatalf("Error adding file: %v", err)
	}
	namespaceGot, err := namespace.GetFile(filePath)
	if err != nil {
		t.Fatalf("Error getting file: %v", err)
	}
	if namespaceGot == nil {
		t.Fatal("File not found")
	}
	fmt.Println(namespaceGot)
	if namespaceGot.metadata.file != "testfile" {
		t.Fatal("File metadata does not match")
	}
}

func TestAddFilePathName(t *testing.T){
	filepath:="/test/test/test.teswt/test";
	namespace:=&namespace{namespaceType: Directory, children: make(map[string]*namespace)}
	metadata:=&metadata{file: "testfile"}
	err := namespace.AddFile(filepath, metadata)
	if err == nil {
		t.Fatalf("Expected error but got none")
	}
	if err.Error()!="file name can't be used in path" {
		t.Fatalf("Expected different error message")
	}
}

func TestAddFileDuplicate(t *testing.T) {
	namespace := &namespace{namespaceType: Directory, children: make(map[string]*namespace)}
	metadata := &metadata{file: "testfile"}
	filePath := "test/test/abc/text.me"
	err := namespace.AddFile(filePath, metadata)
	if err != nil {
		t.Fatalf("Error adding file: %v", err)
	}
	err = namespace.AddFile(filePath, metadata)
	if err == nil {
		t.Fatalf("Expected error but got none")
	}
	if err.Error() != "file already exists" {
		t.Fatalf("Expected different error message")
	}
}

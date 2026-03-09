// Work of
package master

import (
	"fmt"
	"strings"
	"sync"
)

type namespaceType int

const (
	File namespaceType = iota
	Directory
)

type namespace struct {
	lock          sync.RWMutex
	path          string
	namespaceType namespaceType
	children      map[string]*namespace
	metadata      *metadata
}


func (ns *namespace) AddFile(filePath string, metadata *metadata) (error) {
	// Implementation for adding a file
	newFilePath := filePath
	currentNamespace := ns
	for {
		if len(newFilePath) == 0 {
			return fmt.Errorf("file path is empty")
		}
		path := strings.Split(newFilePath, "/")
		pathSegment:=path[0]
		child, exists := currentNamespace.children[pathSegment]
		if len(path)!=1 && strings.ContainsAny(pathSegment,"."){
			return fmt.Errorf("file name can't be used in path");
		}
		if !exists {
			if(len(path)==1){
				newNamespace:=&namespace{namespaceType: File,metadata: metadata}
				currentNamespace.children[pathSegment] = newNamespace
				return nil
			}else{
				newNamespace:=&namespace{namespaceType: Directory,children: make(map[string]*namespace)}
				currentNamespace.children[pathSegment] = newNamespace
				child=newNamespace;
			}
		}
		if child.namespaceType == File {
			if(len(path)==1){
				return fmt.Errorf("file already exists")
			}else{
				return fmt.Errorf("file name can't be used in path ")
			}
		}
		currentNamespace = child
		newFilePath = strings.TrimPrefix(newFilePath, pathSegment+"/")
	}
}

func (ns *namespace) GetFile(filePath string) (*namespace, error) {
	newFilePath := filePath
	currentNamespace := ns
	for {
		if len(newFilePath) == 0 {
			return nil, fmt.Errorf("file path is empty")
		}
		path := strings.Split(newFilePath, "/")
		pathSegment:=path[0]
		child, exists := currentNamespace.children[pathSegment]
		if !exists {
			return nil, fmt.Errorf("file not found")
		}
		if child.namespaceType == File && len(path) == 1 {
			return child, nil
		}
		currentNamespace = child
		newFilePath = strings.TrimPrefix(newFilePath, pathSegment+"/")
	}
}

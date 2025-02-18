package cfs

import (
	"io/fs"
)

type CustomizedFileInfo struct {
	fs.FileInfo
	name string
}

func NewFileInfo(info fs.FileInfo) *CustomizedFileInfo {
	return &CustomizedFileInfo{
		FileInfo: info,
		name:     info.Name(),
	}
}

func (cf *CustomizedFileInfo) ReplaceFileName(name string) {
	cf.name = name
}

func (cf *CustomizedFileInfo) Name() string {
	return cf.name
}

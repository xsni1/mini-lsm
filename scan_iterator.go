package main

import "strings"

type ScanIterator struct {
	innerIterator Iterator
	endBound      string
	isValid       bool
}

func NewScanIterator(innerIter Iterator, endBound string) *ScanIterator {
	return &ScanIterator{
		innerIterator: innerIter,
		endBound:      endBound,
		isValid:       innerIter.IsValid(),
	}
}

func (si *ScanIterator) Next() {
	si.innerIterator.Next()
	if !si.innerIterator.IsValid() {
		si.isValid = false
		return
	}

	if strings.Compare(si.innerIterator.Key(), si.endBound) > 0 {
		si.isValid = false
		return
	}

	si.isValid = true
}

func (si *ScanIterator) Key() string {
	return si.innerIterator.Key()
}

func (si *ScanIterator) Value() string {
	return si.innerIterator.Value()
}

func (si *ScanIterator) IsValid() bool {
	return si.isValid
}

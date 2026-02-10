package main

import "strings"

type TwoMergeIterator struct {
	iter1 Iterator
	iter2 Iterator
}

func NewTwoMergeIterator(iter1, iter2 Iterator) *TwoMergeIterator {

	return &TwoMergeIterator{
		iter1: iter1,
		iter2: iter2,
	}
}

func (tmi *TwoMergeIterator) Next() {
	if tmi.iter1.IsValid() && tmi.iter2.IsValid() {
		// we don't have to FOR loop here since memtables/ssts won't have duplicate keys
		if tmi.iter1.Key() == tmi.iter2.Key() {
			tmi.iter2.Next()
			tmi.iter1.Next()
			return
		}

		if strings.Compare(tmi.iter1.Key(), tmi.iter2.Key()) <= 0 {
			tmi.iter1.Next()
		} else {
			tmi.iter2.Next()
		}

		return
	}

	if tmi.iter1.IsValid() {
		tmi.iter1.Next()
		return
	}

	tmi.iter2.Next()
}

func (tmi *TwoMergeIterator) Key() string {
	if tmi.iter1.IsValid() && tmi.iter2.IsValid() {
		if strings.Compare(tmi.iter1.Key(), tmi.iter2.Key()) <= 0 {
			return tmi.iter1.Key()
		}
		return tmi.iter2.Key()
	}

	if tmi.iter1.IsValid() {
		return tmi.iter1.Key()
	}

	return tmi.iter2.Key()
}

func (tmi *TwoMergeIterator) Value() string {
	if tmi.iter1.IsValid() && tmi.iter2.IsValid() {
		if strings.Compare(tmi.iter1.Key(), tmi.iter2.Key()) <= 0 {
			return tmi.iter1.Value()
		}
		return tmi.iter2.Value()
	}

	if tmi.iter1.IsValid() {
		return tmi.iter1.Value()
	}

	return tmi.iter2.Value()
}

func (tmi *TwoMergeIterator) IsValid() bool {
	return tmi.iter1.IsValid() || tmi.iter2.IsValid()
}

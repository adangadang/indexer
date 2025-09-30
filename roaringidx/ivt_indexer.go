package roaringidx

import (
	"github.com/adangadang/indexer"
	"github.com/adangadang/indexer/parser"
)

type (
	// FieldSetting public settings for configuring a field
	FieldSetting struct {
		Parser    parser.FieldValueParser
		Container string
	}

	FieldMeta struct {
		FieldSetting

		field indexer.BEField
	}

	IvtBEIndexer struct {
		docMaxConjSize int
		data           map[indexer.BEField]BEContainer
	}
)

func NewIvtBEIndexer() *IvtBEIndexer {
	return &IvtBEIndexer{
		data: make(map[indexer.BEField]BEContainer),
	}
}

func (meta *FieldMeta) FieldName() string {
	return string(meta.field)
}

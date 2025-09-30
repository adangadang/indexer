package roaringidx

import (
	"testing"

	"github.com/adangadang/indexer/parser"

	"github.com/adangadang/indexer"
	"github.com/smartystreets/goconvey/convey"
)

func TestNewIvtBEIndexer(t *testing.T) {
	convey.Convey("test new Indexer", t, func() {
		indexer := NewIvtBEIndexer()
		convey.So(indexer, convey.ShouldNotBeNil)
	})
}

func TestIvtBEIndexer_ConfigureField(t *testing.T) {
	convey.Convey("test configure Indexer", t, func() {
		indexer := NewIndexerBuilder()
		convey.So(indexer, convey.ShouldNotBeNil)

		convey.So(func() {
			_ = indexer.ConfigureField("ad_id", FieldSetting{
				Parser:    parser.NewNumberParser(),
				Container: "default",
			})
			_ = indexer.ConfigureField("package", FieldSetting{
				Container: "default",
				Parser:    parser.NewNumberParser(),
			})
		}, convey.ShouldNotPanic)

		convey.So(len(indexer.containerBuilder), convey.ShouldEqual, 2)
	})
}

func TestIvtBEIndexer_AddDocument(t *testing.T) {
	convey.Convey("test configure Indexer", t, func() {
		builder := NewIndexerBuilder()
		convey.So(builder, convey.ShouldNotBeNil)

		_ = builder.ConfigureField("ad_id", FieldSetting{
			Container: "default",
			Parser:    parser.NewNumberParser(),
		})
		_ = builder.ConfigureField("package", FieldSetting{
			Container: "default",
			Parser:    parser.NewStrHashParser(),
		})

		doc1 := indexer.NewDocument(1)
		doc1.AddConjunction(indexer.NewConjunction().
			Include("ad_id", indexer.NewIntValues(100, 101, 108)).
			Include("package", indexer.NewStrValues("com.echoface.be")))
		doc1.AddConjunction(indexer.NewConjunction().
			Include("package", indexer.NewStrValues("com.echoface.x")))

		doc2 := indexer.NewDocument(5)
		doc2.AddConjunction(indexer.NewConjunction().
			Include("ad_id", indexer.NewIntValues(100, 101, 108)).
			Include("package", indexer.NewStrValues("com.echoface.be")))
		doc2.AddConjunction(indexer.NewConjunction().
			Exclude("package", indexer.NewStrValues("com.echoface.not")))

		doc3 := indexer.NewDocument(20)
		doc3.AddConjunctions(indexer.NewConjunction())

		doc4 := indexer.NewDocument(50)
		doc4.AddConjunction(indexer.NewConjunction().
			Exclude("ad_id", indexer.NewIntValues(100, 108)).
			Include("package", indexer.NewStrValues("com.echoface.be")))

		err := builder.AddDocuments(doc1, doc2, doc3, doc4)
		convey.So(err, convey.ShouldBeNil)

		indexer, err := builder.BuildIndexer()
		convey.So(err, convey.ShouldBeNil)
		convey.So(indexer, convey.ShouldNotBeNil)
	})
}

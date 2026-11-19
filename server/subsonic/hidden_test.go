package subsonic

import (
	"github.com/navidrome/navidrome/model"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("visibleIndexesToFull", func() {
	mfs := model.MediaFiles{{ID: "A"}, {ID: "B", Annotations: model.Annotations{Hidden: true}}, {ID: "C"}}

	It("maps indexes of the list without hidden songs to the full list", func() {
		Expect(visibleIndexesToFull(mfs, []int{1})).To(Equal([]int{2}))
		Expect(visibleIndexesToFull(mfs, []int{0, 1})).To(Equal([]int{0, 2}))
	})

	It("ignores indexes out of range", func() {
		Expect(visibleIndexesToFull(mfs, []int{2, -1})).To(BeEmpty())
	})
})

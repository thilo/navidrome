package nativeapi

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"

	"github.com/go-chi/chi/v5"
	"github.com/navidrome/navidrome/model"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

type fakeHiddenRepo struct {
	model.AlbumRepository
	ids    map[string]bool
	hidden map[string]bool
}

func (f *fakeHiddenRepo) Exists(_ context.Context, id string) (bool, error) { return f.ids[id], nil }
func (f *fakeHiddenRepo) SetHidden(_ context.Context, hidden bool, ids ...string) error {
	for _, id := range ids {
		f.hidden[id] = hidden
	}
	return nil
}

var _ = Describe("setHidden", func() {
	var repo *fakeHiddenRepo
	call := func(id, body string) *httptest.ResponseRecorder {
		rctx := chi.NewRouteContext()
		rctx.URLParams.Add("id", id)
		req := httptest.NewRequestWithContext(GinkgoT().Context(), http.MethodPut, "/", strings.NewReader(body))
		req = req.WithContext(contextWithRoute(req, rctx))
		w := httptest.NewRecorder()
		setHidden(w, req, repo)
		return w
	}

	BeforeEach(func() {
		repo = &fakeHiddenRepo{ids: map[string]bool{"a1": true}, hidden: map[string]bool{}}
	})

	It("sets the flag", func() {
		Expect(call("a1", `{"hidden": true}`).Code).To(Equal(http.StatusNoContent))
		Expect(repo.hidden["a1"]).To(BeTrue())
	})
	It("returns 404 for an unknown id", func() {
		Expect(call("zz", `{"hidden": true}`).Code).To(Equal(http.StatusNotFound))
	})
	It("requires the hidden field", func() {
		Expect(call("a1", `{}`).Code).To(Equal(http.StatusBadRequest))
		Expect(repo.hidden).To(BeEmpty())
	})
})

func contextWithRoute(r *http.Request, rctx *chi.Context) context.Context {
	return context.WithValue(r.Context(), chi.RouteCtxKey, rctx)
}

package scanner_test

import (
	"context"
	"testing/fstest"

	"github.com/navidrome/navidrome/conf"
	"github.com/navidrome/navidrome/core/artwork"
	"github.com/navidrome/navidrome/core/metrics"
	"github.com/navidrome/navidrome/core/playlists"
	"github.com/navidrome/navidrome/db"
	"github.com/navidrome/navidrome/db/sqlb"
	"github.com/navidrome/navidrome/model"
	"github.com/navidrome/navidrome/model/request"
	"github.com/navidrome/navidrome/persistence"
	"github.com/navidrome/navidrome/persistence/persistencetest"
	"github.com/navidrome/navidrome/scanner"
	"github.com/navidrome/navidrome/server/events"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

// The scanner runs as an admin user without the hide-hidden mark, so it must still see rows that
// the admin has hidden.
var _ = Describe("Scanner with hidden items", func() {
	var ctx context.Context
	var ds model.DataStore
	var s model.Scanner

	BeforeEach(func() {
		ctx = request.WithUser(GinkgoT().Context(), model.User{ID: "123", IsAdmin: true})
		conf.Update(func(c *conf.Options) { c.DevExternalScanner = false })

		ds = persistence.New(db.Db())
		Expect(ds.User().Put(ctx, &model.User{ID: "123", UserName: "admin", Name: "Admin", IsAdmin: true, NewPassword: "password"})).To(Succeed())
		persistencetest.SetLibraries(ctx, ds, "fake:///music")
		s = scanner.New(ctx, ds, events.NoopBroker(),
			playlists.NewPlaylists(ds, artwork.NewUploader(ds)), metrics.NewNoopInstance())
		Expect(ds.Library().Put(ctx, &model.Library{ID: 1, Name: "Fake Library", Path: "fake:///music"})).To(Succeed())
	})

	It("keeps the flag, detects deletions and counts hidden tracks", func() {
		album := template(_t{"albumartist": "The Beatles", "album": "Revolver", "year": 1966})
		fsys := createFS(fstest.MapFS{
			"The Beatles/Revolver/01 - Taxman.mp3":        album(track(1, "Taxman")),
			"The Beatles/Revolver/02 - Eleanor Rigby.mp3": album(track(2, "Eleanor Rigby")),
		})
		_, err := s.ScanAll(ctx, true)
		Expect(err).ToNot(HaveOccurred())

		mfs, err := ds.MediaFile().GetAll(ctx, model.QueryOptions{Filters: sqlb.Eq{"title": "Taxman"}})
		Expect(err).ToNot(HaveOccurred())
		Expect(mfs).To(HaveLen(1))
		hiddenID := mfs[0].ID
		Expect(ds.MediaFile().(model.HiddenSetter).SetHidden(ctx, true, hiddenID)).To(Succeed())
		Expect(ds.Album().(model.HiddenSetter).SetHidden(ctx, true, mfs[0].AlbumID)).To(Succeed())

		_, err = s.ScanAll(ctx, true)
		Expect(err).ToNot(HaveOccurred())
		mf, err := ds.MediaFile().Get(ctx, hiddenID)
		Expect(err).ToNot(HaveOccurred())
		Expect(mf.Hidden).To(BeTrue())
		albums, err := ds.Album().GetAll(ctx)
		Expect(err).ToNot(HaveOccurred())
		Expect(albums).To(HaveLen(1))
		Expect(albums[0].SongCount).To(Equal(2))

		fsys.Remove("The Beatles/Revolver/01 - Taxman.mp3")
		_, err = s.ScanAll(ctx, false)
		Expect(err).ToNot(HaveOccurred())
		mf, err = ds.MediaFile().Get(ctx, hiddenID)
		Expect(err).ToNot(HaveOccurred())
		Expect(mf.Missing).To(BeTrue())
	})
})

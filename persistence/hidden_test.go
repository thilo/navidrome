package persistence

import (
	"context"

	"github.com/Masterminds/squirrel"
	"github.com/navidrome/navidrome/model"
	"github.com/navidrome/navidrome/model/request"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("hidden flag", func() {
	var (
		ctx       context.Context
		albumRepo *albumRepository
		mfRepo    *mediaFileRepository
		hidAlbum  = "hidden-album-1"
		hidSong   = "hidden-song-1"
	)

	BeforeEach(func() {
		ctx = request.WithUser(GinkgoT().Context(), model.User{ID: "userid", UserName: "johndoe"})
		albumRepo = NewAlbumRepository(ctx, GetDBXBuilder()).(*albumRepository)
		mfRepo = NewMediaFileRepository(ctx, GetDBXBuilder()).(*mediaFileRepository)
		Expect(albumRepo.Put(&model.Album{ID: hidAlbum, LibraryID: 1, Name: "Hide Me"})).To(Succeed())
		Expect(mfRepo.Put(&model.MediaFile{ID: hidSong, LibraryID: 1, AlbumID: hidAlbum, Path: "hidden/1.mp3", Title: "Hide Song"})).To(Succeed())
		DeferCleanup(func() {
			_, _ = albumRepo.executeSQL(squirrel.Delete("album").Where(squirrel.Eq{"id": hidAlbum}))
			_, _ = mfRepo.executeSQL(squirrel.Delete("media_file").Where(squirrel.Eq{"id": hidSong}))
		})
	})

	albumIDs := func(c context.Context, opts ...model.QueryOptions) []string {
		albums, err := NewAlbumRepository(c, GetDBXBuilder()).GetAll(opts...)
		Expect(err).ToNot(HaveOccurred())
		ids := []string{}
		for _, a := range albums {
			ids = append(ids, a.ID)
		}
		return ids
	}
	songIDs := func(c context.Context, opts ...model.QueryOptions) []string {
		mfs, err := NewMediaFileRepository(c, GetDBXBuilder()).GetAll(opts...)
		Expect(err).ToNot(HaveOccurred())
		ids := []string{}
		for _, m := range mfs {
			ids = append(ids, m.ID)
		}
		return ids
	}

	It("hides an album and its tracks, and restores them on unhide", func() {
		Expect(albumRepo.SetHidden(true, hidAlbum)).To(Succeed())

		Expect(albumIDs(ctx)).ToNot(ContainElement(hidAlbum))
		Expect(songIDs(ctx)).ToNot(ContainElement(hidSong))
		n, _ := albumRepo.CountAll(model.QueryOptions{Filters: squirrel.Eq{"album.id": hidAlbum}})
		Expect(n).To(BeZero())

		Expect(albumRepo.SetHidden(false, hidAlbum)).To(Succeed())
		Expect(albumIDs(ctx)).To(ContainElement(hidAlbum))
		Expect(songIDs(ctx)).To(ContainElement(hidSong))
	})

	It("hides a single song without hiding its album", func() {
		Expect(mfRepo.SetHidden(true, hidSong)).To(Succeed())
		Expect(songIDs(ctx)).ToNot(ContainElement(hidSong))
		Expect(albumIDs(ctx)).To(ContainElement(hidAlbum))
	})

	It("includes hidden rows with the context flag", func() {
		Expect(albumRepo.SetHidden(true, hidAlbum)).To(Succeed())
		c := model.WithIncludeHidden(ctx)
		Expect(albumIDs(c)).To(ContainElement(hidAlbum))
		Expect(songIDs(c)).To(ContainElement(hidSong))
	})

	It("includes hidden rows with the include_hidden filter", func() {
		Expect(albumRepo.SetHidden(true, hidAlbum)).To(Succeed())
		opts := model.QueryOptions{Filters: squirrel.And{includeHiddenFilter("include_hidden", "true")}}
		Expect(albumIDs(ctx, opts)).To(ContainElement(hidAlbum))
		Expect(songIDs(ctx, opts)).To(ContainElement(hidSong))
	})

	It("still finds a hidden item by id", func() {
		Expect(albumRepo.SetHidden(true, hidAlbum)).To(Succeed())
		a, err := albumRepo.Get(hidAlbum)
		Expect(err).ToNot(HaveOccurred())
		Expect(a.Hidden).To(BeTrue())
	})

	It("does not hide anything from headless contexts", func() {
		Expect(albumRepo.SetHidden(true, hidAlbum)).To(Succeed())
		Expect(albumIDs(GinkgoT().Context())).To(ContainElement(hidAlbum))
	})
})

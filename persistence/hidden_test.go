package persistence

import (
	"context"

	"github.com/navidrome/navidrome/db/sqlb"
	"github.com/navidrome/navidrome/model"
	"github.com/navidrome/navidrome/model/request"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("hidden flag", func() {
	var (
		ctxA, ctxB context.Context
		albumRepo  *albumRepository
		mfRepo     *mediaFileRepository
		hidAlbum   = "hidden-album-1"
		hidSong    = "hidden-song-1"
		otherSong  = "hidden-song-2"
	)

	asUser := func(u model.User) context.Context {
		return model.WithHideHidden(request.WithUser(GinkgoT().Context(), u))
	}
	albumIDs := func(c context.Context, opts ...model.QueryOptions) []string {
		albums, err := newSQLStore(testDB()).Album().GetAll(c, opts...)
		Expect(err).ToNot(HaveOccurred())
		ids := []string{}
		for _, a := range albums {
			ids = append(ids, a.ID)
		}
		return ids
	}
	songs := func(c context.Context, opts ...model.QueryOptions) model.MediaFiles {
		mfs, err := newSQLStore(testDB()).MediaFile().GetAll(c, opts...)
		Expect(err).ToNot(HaveOccurred())
		return mfs
	}
	songIDs := func(c context.Context, opts ...model.QueryOptions) []string {
		ids := []string{}
		for _, m := range songs(c, opts...) {
			ids = append(ids, m.ID)
		}
		return ids
	}
	hide := func(c context.Context, hidden bool, repo model.HiddenSetter, id string) {
		Expect(repo.SetHidden(c, hidden, id)).To(Succeed())
	}
	albumSetter := newSQLStore(testDB()).Album().(model.HiddenSetter)
	songSetter := newSQLStore(testDB()).MediaFile().(model.HiddenSetter)

	BeforeEach(func() {
		ctxA = asUser(adminUser)
		ctxB = asUser(regularUser)
		albumRepo = newSQLStore(testDB()).Album().(*albumRepository)
		mfRepo = newSQLStore(testDB()).MediaFile().(*mediaFileRepository)
		Expect(albumRepo.Put(ctxA, &model.Album{ID: hidAlbum, LibraryID: 1, Name: "Hide Me"})).To(Succeed())
		Expect(mfRepo.Put(ctxA, &model.MediaFile{ID: hidSong, LibraryID: 1, AlbumID: hidAlbum, Path: "hidden/1.mp3", Title: "Hide Song"})).To(Succeed())
		Expect(mfRepo.Put(ctxA, &model.MediaFile{ID: otherSong, LibraryID: 1, AlbumID: hidAlbum, Path: "hidden/2.mp3", Title: "Other Song"})).To(Succeed())
		DeferCleanup(func() {
			_, _ = albumRepo.executeSQL(ctxA, sqlb.Delete("annotation").Where(sqlb.Eq{"item_id": []string{hidAlbum, hidSong, otherSong}}))
			_, _ = albumRepo.executeSQL(ctxA, sqlb.Delete("album").Where(sqlb.Eq{"id": hidAlbum}))
			_, _ = mfRepo.executeSQL(ctxA, sqlb.Delete("media_file").Where(sqlb.Eq{"id": []string{hidSong, otherSong}}))
		})
	})

	It("hides an album and its songs only for the user who hid it", func() {
		hide(ctxA, true, albumSetter, hidAlbum)

		Expect(albumIDs(ctxA)).ToNot(ContainElement(hidAlbum))
		Expect(songIDs(ctxA)).ToNot(ContainElement(hidSong))
		Expect(albumIDs(ctxB)).To(ContainElement(hidAlbum))
		Expect(songIDs(ctxB)).To(ContainElement(hidSong))
	})

	It("restores the album and its songs on unhide", func() {
		hide(ctxA, true, albumSetter, hidAlbum)
		hide(ctxA, false, albumSetter, hidAlbum)
		Expect(albumIDs(ctxA)).To(ContainElement(hidAlbum))
		Expect(songIDs(ctxA)).To(ContainElement(hidSong))
	})

	It("keeps a song hidden on its own when its album is unhidden", func() {
		hide(ctxA, true, songSetter, hidSong)
		hide(ctxA, true, albumSetter, hidAlbum)
		hide(ctxA, false, albumSetter, hidAlbum)
		Expect(songIDs(ctxA)).ToNot(ContainElement(hidSong))
	})

	It("hides a single song without hiding its album", func() {
		hide(ctxA, true, songSetter, hidSong)
		Expect(songIDs(ctxA)).ToNot(ContainElement(hidSong))
		Expect(albumIDs(ctxA)).To(ContainElement(hidAlbum))
	})

	It("reports the flags of the requesting user", func() {
		hide(ctxA, true, albumSetter, hidAlbum)
		inc := model.QueryOptions{Filters: sqlb.And{includeHiddenFilter("include_hidden", "true")}}
		albums, err := newSQLStore(testDB()).Album().GetAll(ctxA, inc)
		Expect(err).ToNot(HaveOccurred())
		var found bool
		for _, a := range albums {
			if a.ID == hidAlbum {
				found = true
				Expect(a.Hidden).To(BeTrue())
			}
		}
		Expect(found).To(BeTrue())
		for _, m := range songs(ctxA, inc) {
			if m.ID == hidSong {
				Expect(m.Hidden).To(BeTrue())
				Expect(m.AlbumHidden).To(BeTrue())
			}
		}
		for _, m := range songs(ctxB) {
			if m.ID == hidSong {
				Expect(m.Hidden).To(BeFalse())
				Expect(m.AlbumHidden).To(BeFalse())
			}
		}
	})

	It("includes hidden rows with the include_hidden filter", func() {
		hide(ctxA, true, albumSetter, hidAlbum)
		opts := model.QueryOptions{Filters: sqlb.And{includeHiddenFilter("include_hidden", "true")}}
		Expect(albumIDs(ctxA, opts)).To(ContainElement(hidAlbum))
		Expect(songIDs(ctxA, opts)).To(ContainElement(hidSong))
	})

	It("streams hidden rows only with the include_hidden filter", func() {
		hide(ctxA, true, albumSetter, hidAlbum)
		inc := model.QueryOptions{Filters: includeHiddenFilter("include_hidden", "true")}
		haveAlbum := ContainElement(HaveField("ID", hidAlbum))
		haveSong := ContainElement(HaveField("ID", hidSong))
		Expect(collectCursor(albumRepo.GetCursor(ctxA))).ToNot(haveAlbum)
		Expect(collectCursor(albumRepo.GetCursor(ctxA, inc))).To(haveAlbum)
		Expect(collectCursor(mfRepo.GetCursorWithArtwork(ctxA))).ToNot(haveSong)
		Expect(collectCursor(mfRepo.GetCursorWithArtwork(ctxA, inc))).To(haveSong)
	})

	It("still finds a hidden item by id", func() {
		hide(ctxA, true, albumSetter, hidAlbum)
		a, err := newSQLStore(testDB()).Album().Get(ctxA, hidAlbum)
		Expect(err).ToNot(HaveOccurred())
		Expect(a.Hidden).To(BeTrue())
	})

	It("does not filter contexts that are not marked, such as the scanner's", func() {
		hide(ctxA, true, albumSetter, hidAlbum)
		hide(ctxA, true, songSetter, hidSong)
		c := request.WithUser(GinkgoT().Context(), adminUser)
		Expect(albumIDs(c)).To(ContainElement(hidAlbum))
		Expect(songIDs(c)).To(ContainElement(hidSong))
	})

	It("excludes hidden rows from search, random and counts", func() {
		hide(ctxA, true, songSetter, hidSong)
		repo := newSQLStore(testDB()).MediaFile()
		found, err := repo.Search(ctxA, "Hide Song", model.QueryOptions{})
		Expect(err).ToNot(HaveOccurred())
		Expect(found).To(BeEmpty())
		random, err := repo.GetRandom(ctxA, model.QueryOptions{Filters: sqlb.Eq{"media_file.id": hidSong}})
		Expect(err).ToNot(HaveOccurred())
		Expect(random).To(BeEmpty())
		n, _ := repo.CountAll(ctxA, model.QueryOptions{Filters: sqlb.Eq{"media_file.id": hidSong}})
		Expect(n).To(BeZero())
	})

	It("keeps a hidden song in the saved play queue", func() {
		hide(ctxA, true, songSetter, hidSong)
		repo := newSQLStore(testDB()).PlayQueue()
		Expect(repo.Store(ctxA, &model.PlayQueue{UserID: adminUser.ID, Items: model.MediaFiles{{ID: hidSong}}})).To(Succeed())
		DeferCleanup(func() { _ = repo.Clear(ctxA, adminUser.ID) })
		q, err := repo.RetrieveWithMediaFiles(ctxA, adminUser.ID)
		Expect(err).ToNot(HaveOccurred())
		Expect(q.Items).To(HaveLen(1))
		Expect(q.Items[0].ID).To(Equal(hidSong))
	})

	Describe("an album whose songs are all hidden", func() {
		BeforeEach(func() {
			hide(ctxA, true, songSetter, hidSong)
			hide(ctxA, true, songSetter, otherSong)
		})

		It("is hidden for that user only and reports hidden", func() {
			Expect(albumIDs(ctxA)).ToNot(ContainElement(hidAlbum))
			Expect(albumIDs(ctxB)).To(ContainElement(hidAlbum))
			albums, err := newSQLStore(testDB()).Album().GetAll(ctxA, model.QueryOptions{Filters: sqlb.And{includeHiddenFilter("include_hidden", "true")}})
			Expect(err).ToNot(HaveOccurred())
			for _, a := range albums {
				if a.ID == hidAlbum {
					Expect(a.Hidden).To(BeTrue())
				}
			}
		})

		It("becomes visible again when one song is unhidden", func() {
			hide(ctxA, false, songSetter, otherSong)
			Expect(albumIDs(ctxA)).To(ContainElement(hidAlbum))
		})

		It("unhides its songs when the album is unhidden", func() {
			hide(ctxA, false, albumSetter, hidAlbum)
			Expect(albumIDs(ctxA)).To(ContainElement(hidAlbum))
			Expect(songIDs(ctxA)).To(ContainElements(hidSong, otherSong))
		})
	})

	It("does not hide an album without songs", func() {
		Expect(albumRepo.Put(ctxA, &model.Album{ID: "hidden-empty", LibraryID: 1, Name: "Empty"})).To(Succeed())
		DeferCleanup(func() {
			_, _ = albumRepo.executeSQL(ctxA, sqlb.Delete("album").Where(sqlb.Eq{"id": "hidden-empty"}))
		})
		Expect(albumIDs(ctxA)).To(ContainElement("hidden-empty"))
	})

	Describe("an artist whose albums are all hidden", func() {
		const artistID = "hidden-artist-1"
		artistIDs := func(c context.Context, opts ...model.QueryOptions) []string {
			artists, err := newSQLStore(testDB()).Artist().GetAll(c, opts...)
			Expect(err).ToNot(HaveOccurred())
			ids := []string{}
			for _, a := range artists {
				ids = append(ids, a.ID)
			}
			return ids
		}
		withAlbumBy := func(albumID, name string) {
			Expect(albumRepo.Put(ctxA, &model.Album{ID: albumID, LibraryID: 1, Name: name,
				Participants: model.Participants{model.RoleAlbumArtist: {{ID: artistID, Name: "Hide Artist"}}}})).To(Succeed())
		}

		BeforeEach(func() {
			Expect(newSQLStore(testDB()).Artist().Put(ctxA, &model.Artist{ID: artistID, Name: "Hide Artist"})).To(Succeed())
			_, err := albumRepo.executeSQL(ctxA, sqlb.Insert("library_artist").Columns("library_id", "artist_id").Values(1, artistID))
			Expect(err).ToNot(HaveOccurred())
			withAlbumBy(hidAlbum, "Hide Me")
			DeferCleanup(func() {
				_, _ = albumRepo.executeSQL(ctxA, sqlb.Delete("album_artists").Where(sqlb.Eq{"artist_id": artistID}))
				_, _ = albumRepo.executeSQL(ctxA, sqlb.Delete("library_artist").Where(sqlb.Eq{"artist_id": artistID}))
				_, _ = albumRepo.executeSQL(ctxA, sqlb.Delete("artist").Where(sqlb.Eq{"id": artistID}))
				_, _ = albumRepo.executeSQL(ctxA, sqlb.Delete("album").Where(sqlb.Eq{"id": "hidden-album-2"}))
			})
		})

		It("is left out of lists for the user who hid the album only", func() {
			Expect(artistIDs(ctxA)).To(ContainElement(artistID))
			hide(ctxA, true, albumSetter, hidAlbum)
			Expect(artistIDs(ctxA)).ToNot(ContainElement(artistID))
			Expect(artistIDs(ctxB)).To(ContainElement(artistID))
		})

		It("is left out of search, and the include_hidden filter lifts it", func() {
			hide(ctxA, true, albumSetter, hidAlbum)
			found, err := newSQLStore(testDB()).Artist().Search(ctxA, "Hide Artist", model.QueryOptions{})
			Expect(err).ToNot(HaveOccurred())
			Expect(found).To(BeEmpty())
			inc := model.QueryOptions{Filters: sqlb.And{includeHiddenFilter("include_hidden", "true")}}
			Expect(artistIDs(ctxA, inc)).To(ContainElement(artistID))
		})

		It("stays reachable by id", func() {
			hide(ctxA, true, albumSetter, hidAlbum)
			a, err := newSQLStore(testDB()).Artist().Get(ctxA, artistID)
			Expect(err).ToNot(HaveOccurred())
			Expect(a.ID).To(Equal(artistID))
		})

		It("stays visible while one of its albums is visible", func() {
			withAlbumBy("hidden-album-2", "Visible")
			hide(ctxA, true, albumSetter, hidAlbum)
			Expect(artistIDs(ctxA)).To(ContainElement(artistID))
		})

		Describe("with albums in two libraries", func() {
			var lib model.Library
			var onlyLib1, both model.User
			var count func(c context.Context, opts ...model.QueryOptions) int64

			BeforeEach(func() {
				var restricted model.User
				_, lib, restricted = restrictedFixture("hidden-libs")
				onlyLib1 = restricted
				adminCtx := request.WithUser(GinkgoT().Context(), adminUser)
				both = createUserWithLibraries("hidden-both", []int{1, lib.ID})
				ur := newSQLStore(testDB()).User()
				Expect(ur.Put(adminCtx, &both)).To(Succeed())
				Expect(ur.SetUserLibraries(adminCtx, both.ID, []int{1, lib.ID})).To(Succeed())
				DeferCleanup(func() { _ = ur.Delete(adminCtx, both.ID) })

				_, err := albumRepo.executeSQL(ctxA, sqlb.Insert("library_artist").Columns("library_id", "artist_id").Values(lib.ID, artistID))
				Expect(err).ToNot(HaveOccurred())
				Expect(albumRepo.Put(ctxA, &model.Album{ID: "hidden-album-2", LibraryID: lib.ID, Name: "Visible in lib 2",
					Participants: model.Participants{model.RoleAlbumArtist: {{ID: artistID, Name: "Hide Artist"}}}})).To(Succeed())
				Expect(mfRepo.Put(ctxA, &model.MediaFile{ID: "hidden-song-3", LibraryID: lib.ID, AlbumID: "hidden-album-2", Path: "hidden/3.mp3", Title: "Lib 2"})).To(Succeed())
				DeferCleanup(func() {
					_, _ = albumRepo.executeSQL(ctxA, sqlb.Delete("media_file").Where(sqlb.Eq{"id": "hidden-song-3"}))
				})
				count = func(c context.Context, opts ...model.QueryOptions) int64 {
					o := model.QueryOptions{Filters: sqlb.Eq{"artist.id": artistID}}
					if len(opts) > 0 {
						o.Filters = sqlb.And{o.Filters, opts[0].Filters}
					}
					n, err := newSQLStore(testDB()).Artist().CountAll(c, o)
					Expect(err).ToNot(HaveOccurred())
					return n
				}
				setStats := func(libID int, stats string) {
					_, err := albumRepo.executeSQL(ctxA, sqlb.Update("library_artist").Set("stats", stats).
						Where(sqlb.Eq{"artist_id": artistID, "library_id": libID}))
					Expect(err).ToNot(HaveOccurred())
				}
				setStats(1, `{"total":{"a":3,"m":3,"s":1}}`)
				setStats(lib.ID, `{"total":{"a":1,"m":1,"s":1}}`)
				hide(asUser(onlyLib1), true, albumSetter, hidAlbum)
				hide(asUser(both), true, albumSetter, hidAlbum)
			})

			It("is hidden for a user who only sees the library with hidden albums", func() {
				Expect(artistIDs(asUser(onlyLib1))).ToNot(ContainElement(artistID))
				Expect(count(asUser(onlyLib1))).To(BeZero())
			})

			It("stays visible for a user who also sees a library with a visible album", func() {
				Expect(artistIDs(asUser(both))).To(ContainElement(artistID))
				Expect(count(asUser(both))).To(Equal(int64(1)))
			})

			It("keeps the counts of all its libraries, hidden albums included", func() {
				artists, err := newSQLStore(testDB()).Artist().GetAll(asUser(both), model.QueryOptions{Filters: sqlb.Eq{"artist.id": artistID}})
				Expect(err).ToNot(HaveOccurred())
				Expect(artists).To(HaveLen(1))
				Expect(artists[0].AlbumCount).To(Equal(4))
				Expect(artists[0].SongCount).To(Equal(4))
			})

			It("is hidden when the library filter selects the library with hidden albums", func() {
				filter := model.QueryOptions{Filters: artistLibraryIdFilter("library_id", 1)}
				Expect(artistIDs(asUser(both), filter)).ToNot(ContainElement(artistID))
				Expect(count(asUser(both), filter)).To(BeZero())
				other := model.QueryOptions{Filters: artistLibraryIdFilter("library_id", lib.ID)}
				Expect(artistIDs(asUser(both), other)).To(ContainElement(artistID))
			})
		})

		It("is visible to contexts that are not marked", func() {
			hide(ctxA, true, albumSetter, hidAlbum)
			Expect(artistIDs(request.WithUser(GinkgoT().Context(), adminUser))).To(ContainElement(artistID))
		})

		It("is visible when it has no albums", func() {
			_, err := albumRepo.executeSQL(ctxA, sqlb.Delete("album_artists").Where(sqlb.Eq{"artist_id": artistID}))
			Expect(err).ToNot(HaveOccurred())
			Expect(artistIDs(ctxA)).To(ContainElement(artistID))
		})
	})

	Describe("search pages", func() {
		const prefix = "page-"
		ids := []string{prefix + "1", prefix + "2", prefix + "3", prefix + "4"}
		artistIDsOf := []string{"page-artist-1", "page-artist-2", "page-artist-3", "page-artist-4"}
		titles := func(mfs model.MediaFiles) []string {
			res := []string{}
			for _, m := range mfs {
				res = append(res, m.ID)
			}
			return res
		}

		BeforeEach(func() {
			for i, id := range ids {
				Expect(newSQLStore(testDB()).Artist().Put(ctxA, &model.Artist{ID: artistIDsOf[i], Name: "Page " + artistIDsOf[i]})).To(Succeed())
				Expect(albumRepo.Put(ctxA, &model.Album{ID: id, LibraryID: 1, Name: "Page " + id,
					Participants: model.Participants{model.RoleAlbumArtist: {{ID: artistIDsOf[i], Name: "Page " + artistIDsOf[i]}}}})).To(Succeed())
				Expect(mfRepo.Put(ctxA, &model.MediaFile{ID: id, LibraryID: 1, AlbumID: id, Path: "page/" + id + ".mp3", Title: "Page " + id})).To(Succeed())
				_, err := albumRepo.executeSQL(ctxA, sqlb.Insert("library_artist").Columns("library_id", "artist_id").Values(1, artistIDsOf[i]))
				Expect(err).ToNot(HaveOccurred())
			}
			DeferCleanup(func() {
				_, _ = albumRepo.executeSQL(ctxA, sqlb.Delete("annotation").Where(sqlb.Eq{"item_id": ids}))
				_, _ = albumRepo.executeSQL(ctxA, sqlb.Delete("album_artists").Where(sqlb.Eq{"artist_id": artistIDsOf}))
				_, _ = albumRepo.executeSQL(ctxA, sqlb.Delete("library_artist").Where(sqlb.Eq{"artist_id": artistIDsOf}))
				_, _ = albumRepo.executeSQL(ctxA, sqlb.Delete("artist").Where(sqlb.Eq{"id": artistIDsOf}))
				_, _ = albumRepo.executeSQL(ctxA, sqlb.Delete("media_file").Where(sqlb.Eq{"id": ids}))
				_, _ = albumRepo.executeSQL(ctxA, sqlb.Delete("album").Where(sqlb.Eq{"id": ids}))
			})
			// The first two of each kind in natural order are hidden.
			hide(ctxA, true, albumSetter, ids[0])
			hide(ctxA, true, albumSetter, ids[1])
		})

		It("fills a page of songs after skipping hidden ones, and honors the offset", func() {
			repo := newSQLStore(testDB()).MediaFile()
			opts := model.QueryOptions{Max: 2, Filters: sqlb.Eq{"media_file.id": ids}}
			found, err := repo.Search(ctxA, "", opts)
			Expect(err).ToNot(HaveOccurred())
			Expect(titles(found)).To(ConsistOf(ids[2], ids[3]))
			opts = model.QueryOptions{Max: 1, Offset: 1, Filters: sqlb.Eq{"media_file.id": ids}}
			found, err = repo.Search(ctxA, "", opts)
			Expect(err).ToNot(HaveOccurred())
			Expect(titles(found)).To(Equal([]string{ids[3]}))
		})

		It("fills a page of albums after skipping hidden ones, and honors the offset", func() {
			repo := newSQLStore(testDB()).Album()
			found, err := repo.Search(ctxA, "", model.QueryOptions{Max: 2, Filters: sqlb.Eq{"album.id": ids}})
			Expect(err).ToNot(HaveOccurred())
			Expect(found).To(HaveLen(2))
			found, err = repo.Search(ctxA, "", model.QueryOptions{Max: 1, Offset: 1, Filters: sqlb.Eq{"album.id": ids}})
			Expect(err).ToNot(HaveOccurred())
			Expect(found).To(HaveLen(1))
			Expect(found[0].ID).To(Equal(ids[3]))
		})

		It("fills a page of artists after skipping hidden ones, and honors the offset", func() {
			repo := newSQLStore(testDB()).Artist()
			found, err := repo.Search(ctxA, "", model.QueryOptions{Max: 2, Filters: sqlb.Eq{"artist.id": artistIDsOf}})
			Expect(err).ToNot(HaveOccurred())
			Expect(found).To(HaveLen(2))
			found, err = repo.Search(ctxA, "", model.QueryOptions{Max: 1, Offset: 1, Filters: sqlb.Eq{"artist.id": artistIDsOf}})
			Expect(err).ToNot(HaveOccurred())
			Expect(found).To(HaveLen(1))
			Expect(found[0].ID).To(Equal(artistIDsOf[3]))
		})

		It("fills a page of a text search", func() {
			repo := newSQLStore(testDB()).MediaFile()
			found, err := repo.Search(ctxA, "Page", model.QueryOptions{Max: 2, Filters: sqlb.Eq{"media_file.id": ids}})
			Expect(err).ToNot(HaveOccurred())
			Expect(titles(found)).To(ConsistOf(ids[2], ids[3]))
		})
	})
})

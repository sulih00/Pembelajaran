package service

import "github.com/example/playlab-paud/backend/internal/models"

type CatalogService struct{}

func NewCatalogService() *CatalogService {
	return &CatalogService{}
}

func (s *CatalogService) Tracks() []models.LearningTrack {
	return []models.LearningTrack{
		{
			ID:          "track-warna",
			Slug:        "mewarnai",
			Title:       "Mewarnai Interaktif",
			Category:    "art",
			Description: "Belajar warna melalui gambar hewan, buah, kendaraan, dan huruf.",
		},
		{
			ID:          "track-menulis",
			Slug:        "menulis",
			Title:       "Belajar Menulis",
			Category:    "writing",
			Description: "Tracing huruf, angka, dan kata sederhana untuk melatih motorik halus.",
		},
		{
			ID:          "track-hitung",
			Slug:        "berhitung",
			Title:       "Belajar Berhitung",
			Category:    "math",
			Description: "Mengenal angka, menghitung benda, penjumlahan, dan pengurangan sederhana.",
		},
		{
			ID:          "track-baca",
			Slug:        "membaca",
			Title:       "Belajar Membaca",
			Category:    "literacy",
			Description: "Huruf vokal, konsonan, suku kata, dan kata sederhana dengan audio pelafalan.",
		},
		{
			ID:          "track-tebak",
			Slug:        "tebak-gambar",
			Title:       "Tebak Gambar",
			Category:    "quiz",
			Description: "Permainan tebak hewan, buah, warna, dan bentuk.",
		},
		{
			ID:          "track-puzzle",
			Slug:        "puzzle",
			Title:       "Puzzle Edukasi",
			Category:    "puzzle",
			Description: "Puzzle huruf, angka, dan gambar hewan untuk mengasah logika dasar.",
		},
	}
}

func (s *CatalogService) ExercisesByTrack(slug string) []models.Exercise {
	exercises := map[string][]models.Exercise{
		"mewarnai": {
			{ID: "ex-color-animal", TrackSlug: "mewarnai", Title: "Warnai Singa", Difficulty: 1, Kind: "coloring"},
			{ID: "ex-color-fruit", TrackSlug: "mewarnai", Title: "Warnai Buah", Difficulty: 1, Kind: "coloring"},
		},
		"menulis": {
			{ID: "ex-trace-a", TrackSlug: "menulis", Title: "Trace Huruf A", Difficulty: 1, Kind: "tracing"},
			{ID: "ex-trace-1", TrackSlug: "menulis", Title: "Trace Angka 1", Difficulty: 1, Kind: "tracing"},
		},
		"berhitung": {
			{ID: "ex-count-apples", TrackSlug: "berhitung", Title: "Hitung Apel", Difficulty: 1, Kind: "counting"},
		},
		"membaca": {
			{ID: "ex-read-ba", TrackSlug: "membaca", Title: "Baca Suku Kata BA", Difficulty: 1, Kind: "reading"},
		},
		"tebak-gambar": {
			{ID: "ex-guess-animal", TrackSlug: "tebak-gambar", Title: "Tebak Hewan", Difficulty: 1, Kind: "quiz"},
		},
		"puzzle": {
			{ID: "ex-puzzle-letter", TrackSlug: "puzzle", Title: "Puzzle Huruf", Difficulty: 1, Kind: "puzzle"},
		},
	}

	return exercises[slug]
}

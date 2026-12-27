package main

import (
	"bytes"
	"embed"
	"encoding/json"
	"html/template"
	"io/fs"
	"log"
	"net/http"
	"os"
	"path"
	"sort"
	"strings"
	"time"
)

//go:embed static data/festivals.json templates/*.html
var contentFS embed.FS

const (
	heroStockImg     = "https://images.unsplash.com/photo-1582510003544-4d00b7f74220?auto=format&fit=crop&w=1600&q=80"
	festivalStockImg = "https://images.unsplash.com/photo-1548013146-72479768bada?auto=format&fit=crop&w=900&q=80"
	poojaStockImg    = "https://images.unsplash.com/photo-1567591370504-80142b28f1c1?auto=format&fit=crop&w=900&q=80"
	templeMapsURL    = "https://maps.app.goo.gl/ymGpUmYoH4EkZx8VA"
)

type Festival struct {
	ID         string `json:"id"`
	Date       string `json:"date"`
	Name       string `json:"name"`
	Category   string `json:"category"`
	Deity      string `json:"deity"`
	Summary    string `json:"summary"`
	Observance string `json:"observance"`
}

type EventItem struct {
	ID          string `json:"id"`
	Title       string `json:"title"`
	Name        string `json:"name"`
	Date        string `json:"date"`
	Time        string `json:"time"`
	Timing      string `json:"timing"`
	Location    string `json:"location"`
	Category    string `json:"category"`
	Deity       string `json:"deity"`
	Desc        string `json:"desc"`
	Description string `json:"description"`
	Summary     string `json:"summary"`
}

type GalleryItem struct {
	Name    string `json:"name"`
	Title   string `json:"title"`
	Date    string `json:"date"`
	URL     string `json:"url"`
	ImgURL  string `json:"img_url"`
	Caption string `json:"caption"`
}

type HighlightItem struct {
	Tag      string
	Title    string
	Schedule string
	Desc     string
	ImgURL   string
	Link     string
	CTA      string
}

type ScheduleRow struct {
	Time  string
	Title string
	Note  string
}

type WeeklyRow struct {
	Day     string
	Morning string
	Evening string
}

type PageData struct {
	Name            string
	Location        string
	Tagline         string
	Title           string
	ActiveNav       string
	TodayIST        string
	TodayLabel      string
	Notice          string
	HeroImg         string
	MapsURL         string
	Address         string
	Landmark        string
	Phone           string
	Email           string
	Rating          string
	LiveStreamURL   string
	LiveStreamLabel string
	Highlights      []HighlightItem
	TodaySchedule   []ScheduleRow
	WeeklyHours     []WeeklyRow
	WeeklyPujas     []WeeklyRow
	Events          []EventItem
	Gallery         []GalleryItem
	Upcoming        []Festival
	AllFestivals    []Festival
	Categories      []string
	SelectedCat     string
	SelectedYear    string
	PriestNote      string
}

func resolveGalleryImg(gallery []GalleryItem) string {
	for _, item := range gallery {
		lower := strings.ToLower(item.ImgURL)
		if strings.Contains(lower, "temple") || strings.Contains(lower, "gallery") || strings.Contains(lower, "sanctum") {
			return item.ImgURL
		}
	}
	if len(gallery) > 0 {
		return gallery[0].ImgURL
	}
	return heroStockImg
}

func defaultHighlights(gallery []GalleryItem) []HighlightItem {
	// Keep your uploaded temple photo ONLY for the Temple Photo Gallery card.
	galleryImg := resolveGalleryImg(gallery)

	return []HighlightItem{
		{
			Tag:      "Festivals",
			Title:    "2026–2028 Festival Calendar",
			Schedule: "IST · Trichy Observances",
			Desc:     "Filter upcoming utsavam, pradosham, ekadashi, and special abhishekam dates.",
			ImgURL:   festivalStockImg,
			Link:     "/festivals",
			CTA:      "View Festivals",
		},
		{
			Tag:      "Daily Worship",
			Title:    "Poojas & Special Archana",
			Schedule: "Sanctum Schedule",
			Desc:     "Morning and evening abhishekam timings, vratham notes, and live darshan access.",
			ImgURL:   poojaStockImg,
			Link:     "/events",
			CTA:      "Explore Events",
		},
		{
			Tag:      "Darshan",
			Title:    "Temple Photo Gallery",
			Schedule: "TVS Nagar, Trichy",
			Desc:     "Browse embedded temple photographs, vimanam views, and festival moments.",
			ImgURL:   galleryImg,
			Link:     "/gallery",
			CTA:      "Open Gallery",
		},
	}
}

func defaultSchedule() []ScheduleRow {
	return []ScheduleRow{
		{Time: "06:00 AM – 06:30 AM", Title: "Thirupalli Ezhuchi & Nadai Thirappu", Note: "Morning sanctum opening"},
		{Time: "06:30 AM – 08:00 AM", Title: "Abhishekam & Deeparadhana", Note: "Shiva & Vishnu sannidhis"},
		{Time: "11:30 AM – 12:30 PM", Title: "Ucchikala Pooja & Nadai Adaippu", Note: "Midday closing"},
		{Time: "04:30 PM – 08:30 PM", Title: "Evening Darshan, Deeparadhana & Palliyarai", Note: "Evening sanctum darshan"},
	}
}

func defaultWeeklyHours() []WeeklyRow {
	return []WeeklyRow{
		{Day: "Mon – Fri", Morning: "06:00 AM – 12:30 PM", Evening: "04:30 PM – 08:30 PM"},
		{Day: "Sat – Sun", Morning: "06:00 AM – 12:30 PM", Evening: "04:30 PM – 09:00 PM"},
	}
}

func defaultWeeklyPujas() []WeeklyRow {
	return []WeeklyRow{
		{Day: "Pradosham", Morning: "Abhishekam", Evening: "Special Nandi Pooja"},
		{Day: "Ekadashi", Morning: "Vishnu Sahasranamam", Evening: "Deeparadhana"},
		{Day: "Sankatahara Chaturthi", Morning: "Archana", Evening: "Ganapathi Homam / Pooja"},
	}
}

func basePageData(title, activeNav string, nowIST time.Time, gallery []GalleryItem, events []EventItem) PageData {
	today := nowIST.Format("2006-01-02")
	return PageData{
		Name:            "Shri Shiva Vishnu Temple",
		Location:        "Trichy",
		Tagline:         "Sacred Darshan, Panchangam & Festival Observances in Tiruchirappalli",
		Title:           title,
		ActiveNav:       activeNav,
		TodayIST:        today,
		TodayLabel:      "Today's Darshan & Pooja Schedule (" + nowIST.Format("02 Jan 2006") + " IST)",
		Notice:          "",
		HeroImg:         heroStockImg,
		MapsURL:         templeMapsURL,
		Address:         "TVS Nagar, Tiruchirappalli, Tamil Nadu 620020",
		Landmark:        "Near TVS Tolgate, Trichy",
		Phone:           "+91 431 000 0000",
		Email:           "contact@svtemple.example",
		Rating:          "",
		LiveStreamURL:   "https://www.youtube.com",
		LiveStreamLabel: "Watch Live Darshan on YouTube",
		Highlights:      defaultHighlights(gallery),
		TodaySchedule:   defaultSchedule(),
		WeeklyHours:     defaultWeeklyHours(),
		WeeklyPujas:     defaultWeeklyPujas(),
		Events:          events,
		Gallery:         gallery,
	}
}

func loadFestivals() ([]Festival, error) {
	raw, err := contentFS.ReadFile("data/festivals.json")
	if err != nil {
		return nil, err
	}
	var list []Festival
	if err := json.Unmarshal(raw, &list); err != nil {
		return nil, err
	}
	sort.Slice(list, func(i, j int) bool {
		return list[i].Date < list[j].Date
	})
	return list, nil
}

func loadEvents() []EventItem {
	if raw, err := contentFS.ReadFile("data/events.json"); err == nil {
		var list []EventItem
		if json.Unmarshal(raw, &list) == nil && len(list) > 0 {
			for i := range list {
				if list[i].Title == "" {
					list[i].Title = list[i].Name
				}
				if list[i].Time == "" {
					list[i].Time = list[i].Timing
				}
				if list[i].Location == "" {
					list[i].Location = "Shri Shiva Vishnu Temple, TVS Nagar, Trichy"
				}
				if list[i].Desc == "" {
					if list[i].Description != "" {
						list[i].Desc = list[i].Description
					} else {
						list[i].Desc = list[i].Summary
					}
				}
			}
			return list
		}
	}
	return []EventItem{
		{
			ID:          "daily-abhishekam",
			Title:       "Morning Abhishekam & Deeparadhana",
			Name:        "Morning Abhishekam & Deeparadhana",
			Date:        "Daily",
			Time:        "06:30 AM – 08:00 AM IST",
			Timing:      "06:30 AM – 08:00 AM IST",
			Location:    "Moolasthanam, TVS Nagar, Trichy",
			Category:    "Daily Pooja",
			Deity:       "Shiva & Vishnu",
			Desc:        "Daily sanctum abhishekam, archana, and morning darshan.",
			Description: "Daily sanctum abhishekam, archana, and morning darshan.",
			Summary:     "Daily sanctum abhishekam, archana, and morning darshan.",
		},
		{
			ID:          "pradosham",
			Title:       "Pradosham Special Pooja",
			Name:        "Pradosham Special Pooja",
			Date:        "Trayodashi",
			Time:        "04:30 PM – 06:30 PM IST",
			Timing:      "04:30 PM – 06:30 PM IST",
			Location:    "Shiva Sannidhi & Nandi Mandapam",
			Category:    "Vratham",
			Deity:       "Shiva & Nandi",
			Desc:        "Evening abhishekam and Nandi darshan during pradosha-kaala.",
			Description: "Evening abhishekam and Nandi darshan during pradosha-kaala.",
			Summary:     "Evening abhishekam and Nandi darshan during pradosha-kaala.",
		},
		{
			ID:          "ekadashi",
			Title:       "Ekadashi Special Archana",
			Name:        "Ekadashi Special Archana",
			Date:        "Ekadashi",
			Time:        "09:00 AM – 11:00 AM IST",
			Timing:      "09:00 AM – 11:00 AM IST",
			Location:    "Vishnu Sannidhi",
			Category:    "Vratham",
			Deity:       "Vishnu",
			Desc:        "Vishnu sahasranamam chanting and special neivedyam.",
			Description: "Vishnu sahasranamam chanting and special neivedyam.",
			Summary:     "Vishnu sahasranamam chanting and special neivedyam.",
		},
	}
}

func loadGallery() []GalleryItem {
	var items []GalleryItem
	_ = fs.WalkDir(contentFS, "static", func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return nil
		}
		if strings.HasPrefix(p, "static/css/") || strings.HasPrefix(p, "static/js/") {
			return nil
		}
		ext := strings.ToLower(path.Ext(p))
		switch ext {
		case ".jpg", ".jpeg", ".png", ".webp", ".gif":
			base := strings.TrimSuffix(path.Base(p), path.Ext(p))
			title := strings.ReplaceAll(base, "-", " ")
			title = strings.ReplaceAll(title, "_", " ")
			webPath := "/" + strings.TrimPrefix(p, "./")
			items = append(items, GalleryItem{
				Name:    base,
				Title:   title,
				Date:    "Archive",
				URL:     webPath,
				ImgURL:  webPath,
				Caption: title,
			})
		}
		return nil
	})
	sort.Slice(items, func(i, j int) bool {
		return items[i].ImgURL < items[j].ImgURL
	})
	return items
}

func parsePage(name string) *template.Template {
	t := template.Must(
		template.ParseFS(contentFS, "templates/layout.html", "templates/"+name),
	)
	if t.Lookup("content") == nil {
		log.Printf("WARNING: templates/%s does not define {{define \"content\"}}", name)
	}
	return t
}

func withCSP(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Security-Policy",
			"default-src 'self'; "+
				"script-src 'self' 'unsafe-inline'; "+
				"style-src 'self' 'unsafe-inline'; "+
				"img-src 'self' https: data:; "+
				"frame-src https://www.youtube.com https://www.youtube-nocookie.com; "+
				"connect-src 'self'; "+
				"object-src 'none'; base-uri 'self'")
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("Referrer-Policy", "strict-origin-when-cross-origin")
		next.ServeHTTP(w, r)
	})
}

func executeBuffered(w http.ResponseWriter, r *http.Request, tmpl *template.Template, data PageData) {
	var buf bytes.Buffer
	if err := tmpl.ExecuteTemplate(&buf, "layout", data); err != nil {
		log.Printf("template error on %s: %v", r.URL.Path, err)
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	_, _ = buf.WriteTo(w)
}

func renderSimplePage(tmpl *template.Template, title, activeNav string, gallery []GalleryItem, events []EventItem) http.HandlerFunc {
	ist := time.FixedZone("IST", 5*3600+30*60)
	return func(w http.ResponseWriter, r *http.Request) {
		nowIST := time.Now().In(ist)
		data := basePageData(title, activeNav, nowIST, gallery, events)
		executeBuffered(w, r, tmpl, data)
	}
}

func festivalsHandler(tmpl *template.Template, gallery []GalleryItem, events []EventItem) http.HandlerFunc {
	ist := time.FixedZone("IST", 5*3600+30*60)
	return func(w http.ResponseWriter, r *http.Request) {
		all, err := loadFestivals()
		if err != nil {
			http.Error(w, "Unable to load festivals", http.StatusInternalServerError)
			return
		}

		nowIST := time.Now().In(ist)
		today := nowIST.Format("2006-01-02")
		selectedCat := r.URL.Query().Get("category")
		selectedYear := r.URL.Query().Get("year")

		catSet := map[string]struct{}{}
		var upcoming []Festival
		var filtered []Festival

		for _, f := range all {
			catSet[f.Category] = struct{}{}
			if f.Date >= today && len(upcoming) < 6 {
				upcoming = append(upcoming, f)
			}
			if selectedCat != "" && selectedCat != "All" && f.Category != selectedCat {
				continue
			}
			if selectedYear != "" && selectedYear != "All" && (len(f.Date) < 4 || f.Date[:4] != selectedYear) {
				continue
			}
			filtered = append(filtered, f)
		}

		categories := make([]string, 0, len(catSet))
		for c := range catSet {
			categories = append(categories, c)
		}
		sort.Strings(categories)

		data := basePageData("Festivals (2026–2028) — Shri Shiva Vishnu Temple", "festivals", nowIST, gallery, events)
		data.Upcoming = upcoming
		data.AllFestivals = filtered
		data.Categories = categories
		data.SelectedCat = selectedCat
		data.SelectedYear = selectedYear
		data.PriestNote = ""

		executeBuffered(w, r, tmpl, data)
	}
}

func main() {
	staticSub, err := fs.Sub(contentFS, "static")
	if err != nil {
		log.Fatal(err)
	}

	galleryItems := loadGallery()
	eventItems := loadEvents()

	indexTmpl := parsePage("index.html")
	eventsTmpl := parsePage("events.html")
	galleryTmpl := parsePage("gallery.html")
	festivalsTmpl := parsePage("festivals.html")

	mux := http.NewServeMux()
	mux.Handle("/static/", http.StripPrefix("/static/", http.FileServer(http.FS(staticSub))))
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" {
			http.NotFound(w, r)
			return
		}
		renderSimplePage(indexTmpl, "Shri Shiva Vishnu Temple — Trichy", "home", galleryItems, eventItems)(w, r)
	})
	mux.HandleFunc("/events", renderSimplePage(eventsTmpl, "Events & Poojas — Shri Shiva Vishnu Temple", "events", galleryItems, eventItems))
	mux.HandleFunc("/gallery", renderSimplePage(galleryTmpl, "Gallery — Shri Shiva Vishnu Temple", "gallery", galleryItems, eventItems))
	mux.HandleFunc("/festivals", festivalsHandler(festivalsTmpl, galleryItems, eventItems))

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	addr := ":" + port
	log.Printf("Serving Shri Shiva Vishnu Temple on http://localhost%s", addr)
	if err := http.ListenAndServe(addr, withCSP(mux)); err != nil {
		log.Fatal(err)
	}
}

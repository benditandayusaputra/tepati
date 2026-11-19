package demo

import "time"

const (
	tripOrderDays   = 3
	tripShopDays    = 1
	tripArriveDays  = 1
	tripLatestDays  = 3
	tripStaggerDays = 1
)

type tripSpec struct {
	owner       business
	title       string
	description string
	catalog     []catalogEntry
}

var (
	bayuTrip  = business{"Bayu Prasetyo", "bayu", "JASTIPER", "Jastip Mas Bayu", "", citySurabaya, "Tegalsari", -7.2700, 112.7380}
	nisaTrip  = business{"Nisa Amalia", "nisa", "JASTIPER", "Jastip Kak Nisa", "", cityBatu, "Bumiaji", -7.8530, 112.5320}
	rizalTrip = business{"Rizal Hakim", "rizal", "JASTIPER", "Jastip Bang Rizal", "", cityMalang, "Lowokwaru", -7.9550, 112.6200}
	putriTrip = business{"Putri Anggraini", "putri", "JASTIPER", "Jastip Mbak Putri", "", citySidoarjo, "Sidoarjo", -7.4520, 112.7100}
	galihTrip = business{"Galih Ramadhan", "galih", "JASTIPER", "Jastip Mas Galih", "", cityMalang, "Sukun", -7.9900, 112.6150}
)

var neighborTrips = []tripSpec{
	{bayuTrip, "Jastip oleh-oleh Surabaya ke Jakarta", "Lapis kukus, almond crispy, dan bandeng asap dari Surabaya, dikirim ke Jakarta.", []catalogEntry{
		{"Lapis Kukus Pandan", "Toko kue Kedungdoro", 65_000},
		{"Almond Crispy 250 g", "Pusat oleh-oleh Genteng", 85_000},
		{"Bandeng Asap", "Pasar Pabean", 60_000},
	}},
	{nisaTrip, "Jastip buah dan sayur Batu ke Surabaya", "Petik stroberi dan apel segar dari kebun di Batu, dikirim ke Surabaya.", []catalogEntry{
		{"Stroberi Batu 500 g", "Kebun stroberi Pandanrejo", 35_000},
		{"Apel Manalagi 1 kg", "Pasar Batu", 28_000},
		{"Sayur Organik 1 ikat", "Kebun sayur Bumiaji", 15_000},
	}},
	{rizalTrip, "Jastip kuliner Malang ke Surabaya", "Bakpao telo, keripik tempe Sanan, dan pia khas Malang, dikirim ke Surabaya.", []catalogEntry{
		{"Bakpao Telo isi 10", "Toko bakpao Karanglo", 45_000},
		{"Keripik Tempe Sanan 250 g", "Sentra tempe Sanan", 22_000},
		{"Pia Kacang Hijau isi 20", "Toko pia Jl. Kawi", 40_000},
	}},
	{putriTrip, "Jastip Pasar Larangan Sidoarjo ke Malang", "Bandeng presto, kerupuk udang, dan petis dari Pasar Larangan, dikirim ke Malang.", []catalogEntry{
		{"Bandeng Presto isi 5", "Pasar Larangan", 75_000},
		{"Kerupuk Udang 500 g", "Pasar Larangan", 55_000},
		{"Petis Udang 250 g", "Pasar Larangan", 30_000},
	}},
	{galihTrip, "Jastip batik Malangan ke Jakarta", "Kain batik khas Malang dan suvenir topeng dari perajin Malang, dikirim ke Jakarta.", []catalogEntry{
		{"Kain Batik Malangan 2 m", "Perajin batik Celaket", 150_000},
		{"Selendang Batik Tulis", "Galeri batik Kayutangan", 120_000},
		{"Gantungan Kunci Topeng Malang", "Perajin topeng Tumpang", 15_000},
	}},
}

func (s *seeder) openNeighborJastip() error {
	for index, trip := range neighborTrips {
		owner := s.neighbors.travelers[index]
		if _, err := s.openSessionOf(owner.userID, trip.catalog, s.tripPlan(index, trip)); err != nil {
			return err
		}
	}
	return nil
}

func (s *seeder) tripPlan(index int, trip tripSpec) sessionPlan {
	now := s.Today
	deadline := now.Add(dayLength * time.Duration(tripOrderDays+tripStaggerDays*index))
	shopStart := deadline.Add(dayLength * tripShopDays)
	shopEnd := shopStart.Add(dayLength)
	return sessionPlan{
		title: trip.title, description: trip.description, created: now, deadline: deadline, shopStart: shopStart, shopEnd: shopEnd,
		arriveFrom: shopEnd.Add(dayLength * tripArriveDays), arriveTo: shopEnd.Add(dayLength * tripLatestDays),
		approvalMinutes: approvalMinutes,
	}
}

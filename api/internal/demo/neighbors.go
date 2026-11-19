package demo

import (
	"errors"
	"time"

	"github.com/google/uuid"
)

const (
	cookieShelfLifeDays = 90
	sambalShelfLifeDays = 180
	coffeeShelfLifeDays = 365
	tartShelfLifeDays   = 30
	loafShelfLifeDays   = 3
	countDayFromEnd     = 4
	restockDayFromEnd   = 2
)

type neighbors struct {
	hadi      member
	yuni      member
	tini      member
	slamet    member
	wati      member
	travelers []member
	products  map[string]uuid.UUID
	routes    []route
}

type shelf struct {
	owner member
	specs []productSpec
}

type pairing struct {
	store    member
	supplier member
	spec     productSpec
	qty      int
}

var (
	hadiStall    = business{"Hadi Santoso", "hadi", "STORE", "Kios Bumbu Cak Hadi", "KIOS_PASAR", citySurabaya, "Genteng", -7.2575, 112.7381}
	yuniStall    = business{"Yuni Astuti", "yuni", "STORE", "Kios Pasar Bu Yuni", "KIOS_PASAR", citySidoarjo, "Sidoarjo", -7.4478, 112.7183}
	tiniSambal   = business{"Tini Suharti", "tini", "CONSIGNOR", "Sambal Mbok Tini", "", citySidoarjo, "Candi", -7.4890, 112.7120}
	slametCoffee = business{"Slamet Riyadi", "slamet", "CONSIGNOR", "Kopi Dampit Pak Slamet", "", cityMalangLand, "Dampit", -8.2110, 112.7480}
	watiCookies  = business{"Wati Handayani", "wati", "CONSIGNOR", "Kue Kering Bu Wati", "", citySurabaya, "Rungkut", -7.3290, 112.7680}
)

var (
	breadLoafSpec   = productSpec{"ROT-0002", "Roti Tawar", "ROTI_KUE_BASAH", loafShelfLifeDays, 15_000, 12_500}
	sugarDonutSpec  = productSpec{"ROT-0003", "Donat Gula", "ROTI_KUE_BASAH", breadShelfLifeDays, 3_000, 2_500}
	appleChipsSpec  = productSpec{"KER-0002", "Keripik Apel", "KERIPIK_KERUPUK", cookieShelfLifeDays, 25_000, 20_000}
	tempeChipsSpec  = productSpec{"KER-0003", "Keripik Tempe", "KERIPIK_KERUPUK", chipsShelfLifeDays, 12_000, 9_500}
	browniesSpec    = productSpec{"BOL-0002", "Brownies Kukus", "ROTI_KUE_BASAH", cakeShelfLifeDays, 35_000, 30_000}
	swissRollSpec   = productSpec{"BOL-0003", "Bolu Gulung", "ROTI_KUE_BASAH", loafShelfLifeDays, 30_000, 25_000}
	garlicSambal    = productSpec{"SAM-0001", "Sambal Bawang", "SAMBAL_BUMBU", sambalShelfLifeDays, 25_000, 20_000}
	shrimpSambal    = productSpec{"SAM-0002", "Sambal Terasi", "SAMBAL_BUMBU", sambalShelfLifeDays, 22_000, 18_000}
	bajakSambal     = productSpec{"SAM-0003", "Sambal Bajak", "SAMBAL_BUMBU", sambalShelfLifeDays, 22_000, 18_000}
	robustaSpec     = productSpec{"KOP-0001", "Kopi Bubuk Robusta", "MINUMAN", coffeeShelfLifeDays, 35_000, 28_000}
	arabicaSpec     = productSpec{"KOP-0002", "Kopi Biji Arabika", "MINUMAN", coffeeShelfLifeDays, 65_000, 55_000}
	tubrukSpec      = productSpec{"KOP-0003", "Kopi Tubruk Dampit", "MINUMAN", coffeeShelfLifeDays, 20_000, 16_000}
	nastarSpec      = productSpec{"KUE-0001", "Nastar", "KUE_KERING_CAMILAN", cookieShelfLifeDays, 85_000, 70_000}
	snowballSpec    = productSpec{"KUE-0002", "Putri Salju", "KUE_KERING_CAMILAN", cookieShelfLifeDays, 75_000, 62_000}
	pineappleTartSp = productSpec{"KUE-0003", "Tart Nanas", "KUE_KERING_CAMILAN", tartShelfLifeDays, 60_000, 50_000}
)

func (s *seeder) createNeighbors() error {
	if err := s.enlistNeighbors(); err != nil {
		return err
	}
	s.neighbors.products = map[string]uuid.UUID{}
	for _, row := range s.shelves() {
		for _, spec := range row.specs {
			id, err := s.product(row.owner, spec)
			if err != nil {
				return err
			}
			s.neighbors.products[spec.sku] = id
		}
	}
	return s.pairNeighbors()
}

func (s *seeder) enlistNeighbors() error {
	var err error
	targets := []*member{&s.neighbors.hadi, &s.neighbors.yuni, &s.neighbors.tini, &s.neighbors.slamet, &s.neighbors.wati}
	for index, spec := range []business{hadiStall, yuniStall, tiniSambal, slametCoffee, watiCookies} {
		if *targets[index], err = s.business(spec); err != nil {
			return err
		}
	}
	for _, trip := range neighborTrips {
		traveler, err := s.business(trip.owner)
		if err != nil {
			return err
		}
		s.neighbors.travelers = append(s.neighbors.travelers, traveler)
	}
	return errors.Join(s.storeHours(s.neighbors.hadi.orgID, time.Sunday), s.storeHours(s.neighbors.yuni.orgID, time.Sunday))
}

func (s *seeder) shelves() []shelf {
	return []shelf{
		{s.cast.consignor, []productSpec{breadLoafSpec, sugarDonutSpec}},
		{s.cast.lilis, []productSpec{appleChipsSpec, tempeChipsSpec}},
		{s.cast.dewi, []productSpec{browniesSpec, swissRollSpec}},
		{s.neighbors.tini, []productSpec{garlicSambal, shrimpSambal, bajakSambal}},
		{s.neighbors.slamet, []productSpec{robustaSpec, arabicaSpec, tubrukSpec}},
		{s.neighbors.wati, []productSpec{nastarSpec, snowballSpec, pineappleTartSp}},
	}
}

func (s *seeder) pairings() []pairing {
	return []pairing{
		{s.neighbors.hadi, s.neighbors.tini, garlicSambal, 12},
		{s.neighbors.hadi, s.neighbors.slamet, robustaSpec, 10},
		{s.neighbors.yuni, s.neighbors.wati, nastarSpec, 8},
		{s.neighbors.yuni, s.neighbors.tini, shrimpSambal, 12},
		{s.cast.rina, s.cast.lilis, appleChipsSpec, 15},
		{s.cast.coffee, s.neighbors.slamet, arabicaSpec, 6},
	}
}

func (s *seeder) pairNeighbors() error {
	for _, pair := range s.pairings() {
		productID := s.neighbors.products[pair.spec.sku]
		terms := term{productID: productID, model: "FIXED_DEPOSIT", retailPrice: pair.spec.retailPrice, depositPrice: pair.spec.depositPrice}
		partnershipID, err := s.partnership(pair.store.orgID, pair.supplier.orgID, "ON_COUNT", terms)
		if err != nil {
			return err
		}
		s.neighbors.routes = append(s.neighbors.routes, route{
			partnershipID: partnershipID, store: pair.store, supplier: pair.supplier, productID: productID, qty: pair.qty,
		})
	}
	return nil
}

func (s *seeder) stockNeighbors() error {
	days := s.openDays()
	countDay, restockDay := days[len(days)-countDayFromEnd], days[len(days)-restockDayFromEnd]
	for _, line := range s.neighbors.routes {
		if err := s.sellOnce(countDay, line); err != nil {
			return err
		}
	}
	s.at(restockDay, morningMinute)
	for _, line := range s.neighbors.routes {
		if err := s.deliver(line); err != nil {
			return err
		}
	}
	return nil
}

func (s *seeder) sellOnce(day int, line route) error {
	s.at(day, morningMinute)
	if err := s.deliver(line); err != nil {
		return err
	}
	s.at(day, eveningMinute)
	countID, err := s.count(day, line)
	if err != nil {
		return err
	}
	s.at(day, confirmMinute)
	return s.confirmAndPay(line, countID)
}

package demo

import (
	"fmt"
	"strings"

	"github.com/google/uuid"

	"github.com/benditandayusaputra/tepati/api/internal/auth/adapter/store/authdb"
	authdomain "github.com/benditandayusaputra/tepati/api/internal/auth/domain"
	"github.com/benditandayusaputra/tepati/api/internal/demo/demodb"
	"github.com/benditandayusaputra/tepati/api/internal/org/adapter/store/orgdb"
	"github.com/benditandayusaputra/tepati/api/internal/testhooks/testhooksdb"
)

const (
	cityMalang     = "35.73"
	cityBatu       = "35.79"
	cityJakSouth   = "31.74"
	cityJakCentral = "31.71"
	citySurabaya   = "35.78"
	citySidoarjo   = "35.15"
	cityMalangLand = "35.07"
	sampleWhatsApp = "6281234567890"
	emailDomain    = "@demo.tepati.id"
)

type business struct {
	ownerName string
	email     string
	kind      string
	name      string
	storeKind string
	cityCode  string
	district  string
	latitude  float64
	longitude float64
}

type member struct {
	userID uuid.UUID
	orgID  uuid.UUID
}

type cast struct {
	store     member
	darto     member
	consignor member
	lilis     member
	jastiper  member
	rina      member
	dewi      member
	coffee    member
	buyer     uuid.UUID
	friend    uuid.UUID
}

type savedAddress struct {
	userID  uuid.UUID
	address authdomain.DeliveryAddress
}

var (
	sriShop      = business{"Sri Rahayu", "toko", "STORE", "Warung Bu Sri", "WARUNG", cityMalang, "Lowokwaru", -7.9524, 112.6145}
	dartoCanteen = business{"Darto Wibowo", "darto", "STORE", "Kantin Pak Darto", "KANTIN", cityMalang, "Lowokwaru", -7.9466, 112.6150}
	antonBakery  = business{"Anton Wijaya", "penitip", "CONSIGNOR", "Roti Mas Anton", "", cityMalang, "Lowokwaru", -7.9440, 112.6200}
	lilisChips   = business{"Lilis Suryani", "lilis", "CONSIGNOR", "Keripik Bu Lilis", "", cityBatu, "Batu", -7.8710, 112.5260}
	larasTrip    = business{"Laras Pratiwi", "jastiper", "JASTIPER", "Jastip Mbak Laras", "", cityMalang, "Klojen", -7.9797, 112.6304}
	rinaShop     = business{"Rina Kartika", "rina", "STORE", "Toko Rina", "OLEH_OLEH", cityBatu, "Batu", -7.8670, 112.5240}
	dewiCakes    = business{"Dewi Lestari", "dewi", "CONSIGNOR", "Kue Bolu Dewi", "", cityMalang, "Klojen", -7.9800, 112.6310}
	coffeeShop   = business{"Yoga Pranata", "yoga", "STORE", "Kedai Kopi Senja", "KAFE", cityMalang, "Lowokwaru", -7.9390, 112.6080}
)

func (s *seeder) createCast() error {
	var err error
	members := []*member{&s.cast.store, &s.cast.darto, &s.cast.consignor, &s.cast.lilis, &s.cast.jastiper, &s.cast.rina, &s.cast.dewi}
	for index, spec := range []business{sriShop, dartoCanteen, antonBakery, lilisChips, larasTrip, rinaShop, dewiCakes} {
		if *members[index], err = s.business(spec); err != nil {
			return err
		}
	}
	if s.cast.coffee, err = s.business(coffeeShop); err != nil {
		return err
	}
	if s.cast.buyer, err = s.user("Dimas Saputra", "pemesan"); err != nil {
		return err
	}
	if s.cast.friend, err = s.user("Ayu Lestari", "ayu"); err != nil {
		return err
	}
	return s.saveAddresses()
}

func (s *seeder) saveAddresses() error {
	addresses := []savedAddress{
		{s.cast.buyer, authdomain.DeliveryAddress{
			Label: "Rumah", Recipient: "Dimas Saputra", Phone: sampleWhatsApp, Address: buyerAddress, CityCode: cityJakSouth, PostalCode: "12110",
		}},
		{s.cast.buyer, authdomain.DeliveryAddress{
			Label: "Kantor", Recipient: "Dimas Saputra", Phone: sampleWhatsApp, Address: "Jl. Contoh No. 8, Menteng", CityCode: cityJakCentral, PostalCode: "10310",
		}},
		{s.cast.friend, authdomain.DeliveryAddress{
			Label: "Rumah", Recipient: "Ayu Lestari", Phone: sampleWhatsApp, Address: friendAddress, CityCode: citySurabaya, PostalCode: "60281",
		}},
	}
	for _, saved := range addresses {
		if err := s.saveAddress(saved); err != nil {
			return err
		}
	}
	return nil
}

func (s *seeder) saveAddress(saved savedAddress) error {
	address, fields := authdomain.NormalizeDeliveryAddress(saved.address)
	if len(fields) > 0 {
		return fmt.Errorf("demo address %s: %v", address.Label, fields)
	}
	_, err := authdb.New(s.Pool).InsertDeliveryAddress(s.ctx, authdb.InsertDeliveryAddressParams{
		ID: uuid.New(), UserID: saved.userID, Label: address.Label, Recipient: address.Recipient, Phone: address.Phone,
		Address: address.Address, PostalCode: address.PostalCode, CreatedAt: s.Clock.Now(), CityCode: address.CityCode,
	})
	if err != nil {
		return fmt.Errorf("demo address %s: %w", address.Label, err)
	}
	return nil
}

func (s *seeder) business(spec business) (member, error) {
	userID, err := s.user(spec.ownerName, spec.email)
	if err != nil {
		return member{}, err
	}
	orgID, err := s.organization(userID, spec)
	if err != nil {
		return member{}, err
	}
	if err := s.listing(orgID, spec); err != nil {
		return member{}, err
	}
	owner := member{userID: userID, orgID: orgID}
	return owner, s.decorate(owner, slugOf(spec.name))
}

func (s *seeder) user(fullName, mailbox string) (uuid.UUID, error) {
	id, at := uuid.New(), s.Clock.Now()
	queries := authdb.New(s.Pool)
	err := queries.CreateUser(s.ctx, authdb.CreateUserParams{
		ID: id, Email: mailbox + emailDomain, PasswordHash: s.Hasher.Hash(Password), FullName: fullName,
		Whatsapp: sampleWhatsApp, AgeConfirmedAt: at, PrivacyAcceptedAt: at, CreatedAt: at,
	})
	if err == nil {
		err = queries.MarkEmailVerified(s.ctx, authdb.MarkEmailVerifiedParams{ID: id, VerifiedAt: &at})
	}
	if err == nil {
		err = demodb.New(s.Pool).MarkDemoUser(s.ctx, id)
	}
	if err != nil {
		return uuid.Nil, fmt.Errorf("demo user %s: %w", mailbox, err)
	}
	return id, nil
}

func (s *seeder) organization(ownerID uuid.UUID, spec business) (uuid.UUID, error) {
	queries := orgdb.New(s.Pool)
	city, err := queries.GetCity(s.ctx, spec.cityCode)
	if err != nil {
		return uuid.Nil, fmt.Errorf("demo city %s: %w", spec.cityCode, err)
	}
	province, err := queries.GetProvince(s.ctx, city.ProvinceCode)
	if err != nil {
		return uuid.Nil, fmt.Errorf("demo province: %w", err)
	}
	id, at := uuid.New(), s.Clock.Now()
	err = queries.CreateOrganization(s.ctx, orgdb.CreateOrganizationParams{
		ID: id, Type: spec.kind, Name: spec.name, Slug: slugOf(spec.name), Description: "Usaha contoh untuk mencoba Tepati.",
		Whatsapp: sampleWhatsApp, Address: "Jl. Contoh No. 1", ProvinceCode: province.Code, CityCode: city.Code,
		District: spec.district, Timezone: province.Timezone, CreatedAt: at,
	})
	if err == nil {
		err = queries.CreateMembership(s.ctx, orgdb.CreateMembershipParams{OrganizationID: id, UserID: ownerID, CreatedAt: at})
	}
	if err == nil {
		err = demodb.New(s.Pool).MarkDemoOrganization(s.ctx, id)
	}
	if err != nil {
		return uuid.Nil, fmt.Errorf("demo organization %s: %w", spec.name, err)
	}
	return id, nil
}

func (s *seeder) listing(orgID uuid.UUID, spec business) error {
	queries := testhooksdb.New(s.Pool)
	if spec.storeKind != "" {
		profile := testhooksdb.InsertStoreProfileParams{OrganizationID: orgID, StoreKind: &spec.storeKind, UpdatedAt: s.Clock.Now()}
		if err := queries.InsertStoreProfile(s.ctx, profile); err != nil {
			return fmt.Errorf("demo store profile: %w", err)
		}
	}
	err := queries.SetOrganizationLocation(s.ctx, testhooksdb.SetOrganizationLocationParams{
		Longitude: spec.longitude, Latitude: spec.latitude, IsListed: true, ID: orgID,
	})
	if err != nil {
		return fmt.Errorf("demo listing: %w", err)
	}
	return nil
}

func slugOf(name string) string {
	return strings.ReplaceAll(strings.ToLower(name), " ", "-")
}

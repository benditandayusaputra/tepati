package domain

type ProfileFacts struct {
	Type               Type
	IsOwnerVerified    bool
	HasName            bool
	HasCity            bool
	HasLocation        bool
	HasDescription     bool
	HasLogo            bool
	HasStoreKind       bool
	AcceptedCategories int
	Photos             int
	ActiveProducts     int
	PaymentMethods     int
	HasHomeCity        bool
	HasBio             bool
}

type requirement struct {
	label     string
	isMet     func(ProfileFacts) bool
	isListing bool
}

var commonRequirements = []requirement{
	{"nama usaha", func(f ProfileFacts) bool { return f.HasName }, true},
	{"kota", func(f ProfileFacts) bool { return f.HasCity }, true},
	{"lokasi", func(f ProfileFacts) bool { return f.HasLocation }, true},
	{"deskripsi", func(f ProfileFacts) bool { return f.HasDescription }, false},
	{"logo", func(f ProfileFacts) bool { return f.HasLogo }, false},
}

var typeRequirements = map[Type][]requirement{
	TypeStore: {
		{"jenis toko", func(f ProfileFacts) bool { return f.HasStoreKind }, true},
		{"kategori yang diterima", func(f ProfileFacts) bool { return f.AcceptedCategories > 0 }, true},
		{"foto toko", func(f ProfileFacts) bool { return f.Photos > 0 }, false},
	},
	TypeConsignor: {
		{"satu produk aktif", func(f ProfileFacts) bool { return f.ActiveProducts > 0 }, true},
		{"cara bayar", func(f ProfileFacts) bool { return f.PaymentMethods > 0 }, false},
	},
	TypeJastiper: {
		{"cara bayar", func(f ProfileFacts) bool { return f.PaymentMethods > 0 }, true},
		{"kota domisili", func(f ProfileFacts) bool { return f.HasHomeCity }, false},
		{"bio", func(f ProfileFacts) bool { return f.HasBio }, false},
	},
}

type Completeness struct {
	Done    int
	Total   int
	Missing []string
}

func ProfileCompleteness(facts ProfileFacts) Completeness {
	completeness := Completeness{Missing: []string{}}
	for _, item := range requirementsOf(facts.Type) {
		completeness.Total++
		if item.isMet(facts) {
			completeness.Done++
		} else {
			completeness.Missing = append(completeness.Missing, item.label)
		}
	}
	return completeness
}

func ListingBlockers(facts ProfileFacts) []string {
	blockers := []string{}
	if !facts.IsOwnerVerified {
		blockers = append(blockers, "verifikasi email")
	}
	for _, item := range requirementsOf(facts.Type) {
		if item.isListing && !item.isMet(facts) {
			blockers = append(blockers, item.label)
		}
	}
	return blockers
}

func requirementsOf(orgType Type) []requirement {
	return append(append([]requirement{}, commonRequirements...), typeRequirements[orgType]...)
}

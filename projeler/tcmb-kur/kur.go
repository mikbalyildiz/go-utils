// Package tcmbkur, Türkiye Cumhuriyet Merkez Bankası'nın yayımladığı
// gösterge niteliğindeki döviz kurlarını okur.
// (Package tcmbkur reads the indicative exchange rates published by the
// Central Bank of the Republic of Türkiye.)
//
// Kurlar her iş günü yaklaşık 15:30'da yayımlanır. Hafta sonu ve resmî
// tatillerde bülten yoktur; bu durumda son yayımlanan bülten kullanılır.
// (Rates are published every business day at about 15:30. There is no
// bulletin on weekends and public holidays; the last published one is used.)
package tcmbkur

import (
	"encoding/xml"
	"fmt"
	"sort"
	"strconv"
	"strings"
	"time"
)

// Tur, bir kurun hangi alış ya da satış fiyatı olduğunu belirtir.
// (Kind tells which buying or selling price a rate is.)
type Tur int

const (
	// DovizAlis, döviz alış kurudur.
	// (DovizAlis is the forex buying rate.)
	DovizAlis Tur = iota
	// DovizSatis, döviz satış kurudur; çoğu muhasebe işleminde bu kullanılır.
	// (DovizSatis is the forex selling rate, the one most bookkeeping uses.)
	DovizSatis
	// EfektifAlis, efektif (banknot) alış kurudur.
	// (EfektifAlis is the banknote buying rate.)
	EfektifAlis
	// EfektifSatis, efektif (banknot) satış kurudur.
	// (EfektifSatis is the banknote selling rate.)
	EfektifSatis
)

// String, kur türünün Türkçe adını döndürür.
// (String returns the Turkish name of the kind.)
func (t Tur) String() string {
	switch t {
	case DovizAlis:
		return "döviz alış"
	case DovizSatis:
		return "döviz satış"
	case EfektifAlis:
		return "efektif alış"
	case EfektifSatis:
		return "efektif satış"
	}
	return fmt.Sprintf("Tur(%d)", int(t))
}

// TurAyristir, komut satırında kullanılan kısa adı Tur değerine çevirir.
// (TurAyristir turns the short name used on the command line into a Tur.)
func TurAyristir(s string) (Tur, error) {
	switch strings.ToLower(s) {
	case "doviz-alis", "alis":
		return DovizAlis, nil
	case "doviz-satis", "satis", "":
		return DovizSatis, nil
	case "efektif-alis":
		return EfektifAlis, nil
	case "efektif-satis":
		return EfektifSatis, nil
	}
	return 0, fmt.Errorf("bilinmeyen kur türü %q (unknown rate kind)", s)
}

// Kur, bir para biriminin bültendeki satırıdır. Fiyatlar Birim kadar
// yabancı paranın Türk lirası karşılığıdır; sıfır, bültende boş demektir.
// (Kur is one currency's line in the bulletin. Prices are the lira value
// of Birim units of the currency; zero means the bulletin left it empty.)
type Kur struct {
	Kod          string  `json:"kod"`
	Isim         string  `json:"isim"`
	IngilizceAd  string  `json:"ingilizce_ad"`
	Birim        int     `json:"birim"`
	DovizAlis    float64 `json:"doviz_alis"`
	DovizSatis   float64 `json:"doviz_satis"`
	EfektifAlis  float64 `json:"efektif_alis"`
	EfektifSatis float64 `json:"efektif_satis"`
}

// Fiyat, istenen türdeki fiyatı bir birim yabancı para için döndürür.
// Örneğin JPY bültende 100 birim üzerinden verilir; burada 1 yen olur.
// (Fiyat returns the price of the requested kind for a single unit of the
// currency. JPY, for example, is quoted per 100 units; here it is per yen.)
func (k Kur) Fiyat(t Tur) (float64, bool) {
	var v float64
	switch t {
	case DovizAlis:
		v = k.DovizAlis
	case DovizSatis:
		v = k.DovizSatis
	case EfektifAlis:
		v = k.EfektifAlis
	case EfektifSatis:
		v = k.EfektifSatis
	}
	if v == 0 || k.Birim <= 0 {
		return 0, false
	}
	return v / float64(k.Birim), true
}

// Bulten, bir günün tüm kurlarıdır.
// (Bulten is all the rates of one day.)
type Bulten struct {
	Tarih    time.Time `json:"tarih"`
	BultenNo string    `json:"bulten_no"`
	Kurlar   []Kur     `json:"kurlar"`
}

// Kur, koda göre bir para birimini bulur; büyük-küçük harf fark etmez.
// (Kur finds a currency by code, ignoring case.)
func (b *Bulten) Kur(kod string) (Kur, bool) {
	kod = strings.ToUpper(strings.TrimSpace(kod))
	for _, k := range b.Kurlar {
		if k.Kod == kod {
			return k, true
		}
	}
	return Kur{}, false
}

// Cevir, bir tutarı iki para birimi arasında lira üzerinden çevirir.
// "TRY" her iki tarafta da kullanılabilir.
// (Cevir converts an amount between two currencies through the lira.
// "TRY" can be used on either side.)
func (b *Bulten) Cevir(tutar float64, kaynak, hedef string, t Tur) (float64, error) {
	lira, err := b.liraDegeri(kaynak, t)
	if err != nil {
		return 0, err
	}
	hedefLira, err := b.liraDegeri(hedef, t)
	if err != nil {
		return 0, err
	}
	return tutar * lira / hedefLira, nil
}

// liraDegeri, bir birim paranın kaç lira ettiğini döndürür.
// (liraDegeri returns how many lira one unit of the currency is worth.)
func (b *Bulten) liraDegeri(kod string, t Tur) (float64, error) {
	if strings.EqualFold(kod, "TRY") || strings.EqualFold(kod, "TL") {
		return 1, nil
	}
	k, ok := b.Kur(kod)
	if !ok {
		return 0, fmt.Errorf("%s bültende yok (%s is not in the bulletin)", strings.ToUpper(kod), strings.ToUpper(kod))
	}
	v, ok := k.Fiyat(t)
	if !ok {
		return 0, fmt.Errorf("%s için %s kuru yayımlanmamış (no %s rate published for %s)", k.Kod, t, t, k.Kod)
	}
	return v, nil
}

// xmlBulten, TCMB'nin XML biçimini birebir karşılar.
// (xmlBulten mirrors TCMB's XML format one to one.)
type xmlBulten struct {
	Tarih    string `xml:"Tarih,attr"`
	BultenNo string `xml:"Bulten_No,attr"`
	Kurlar   []struct {
		Kod          string `xml:"Kod,attr"`
		Birim        string `xml:"Unit"`
		Isim         string `xml:"Isim"`
		IngilizceAd  string `xml:"CurrencyName"`
		DovizAlis    string `xml:"ForexBuying"`
		DovizSatis   string `xml:"ForexSelling"`
		EfektifAlis  string `xml:"BanknoteBuying"`
		EfektifSatis string `xml:"BanknoteSelling"`
	} `xml:"Currency"`
}

// Ayristir, TCMB'nin XML bültenini okur.
// (Ayristir parses TCMB's XML bulletin.)
func Ayristir(veri []byte) (*Bulten, error) {
	var x xmlBulten
	if err := xml.Unmarshal(veri, &x); err != nil {
		return nil, fmt.Errorf("bülten okunamadı (cannot parse bulletin): %w", err)
	}
	tarih, err := time.Parse("02.01.2006", x.Tarih)
	if err != nil {
		return nil, fmt.Errorf("bülten tarihi geçersiz %q (invalid bulletin date): %w", x.Tarih, err)
	}
	b := &Bulten{Tarih: tarih, BultenNo: x.BultenNo}
	for _, c := range x.Kurlar {
		birim, err := strconv.Atoi(strings.TrimSpace(c.Birim))
		if err != nil {
			return nil, fmt.Errorf("%s birimi geçersiz %q (invalid unit)", c.Kod, c.Birim)
		}
		k := Kur{
			Kod:         strings.TrimSpace(c.Kod),
			Isim:        strings.TrimSpace(c.Isim),
			IngilizceAd: strings.TrimSpace(c.IngilizceAd),
			Birim:       birim,
		}
		alanlar := []struct {
			hedef *float64
			metin string
		}{
			{&k.DovizAlis, c.DovizAlis}, {&k.DovizSatis, c.DovizSatis},
			{&k.EfektifAlis, c.EfektifAlis}, {&k.EfektifSatis, c.EfektifSatis},
		}
		for _, a := range alanlar {
			if *a.hedef, err = sayi(a.metin); err != nil {
				return nil, fmt.Errorf("%s kuru geçersiz (invalid rate): %w", k.Kod, err)
			}
		}
		b.Kurlar = append(b.Kurlar, k)
	}
	sort.SliceStable(b.Kurlar, func(i, j int) bool { return b.Kurlar[i].Kod < b.Kurlar[j].Kod })
	return b, nil
}

// sayi, bültendeki ondalık sayıyı okur; boş alan sıfır olur.
// (sayi reads a decimal from the bulletin; an empty field becomes zero.)
func sayi(s string) (float64, error) {
	s = strings.TrimSpace(s)
	if s == "" {
		return 0, nil
	}
	return strconv.ParseFloat(s, 64)
}

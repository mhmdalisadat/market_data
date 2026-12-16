package registry

import "github.com/avent/market-data/internal/domain"

const (
	ProviderTGJU   = "tgju"
	ProviderTSETMC = "tsetmc"
	ProviderYahoo  = "yahoo"
)

// DefaultAssets is the initial catalog requested for this service.
// TGJU profile identifiers were verified against live profile pages.
// TSETMC tickers are the Persian symbols used by the market watch JSON feed.
// gc30 is the current Tehran Stock Exchange overall index.
// The older bourse profile is intentionally excluded because it is stale.
// Stock entries keep the earlier catalog and add the two largest ordinary shares
// in each active TSE industry group. Rank is closing price times shares outstanding.
// Duplicate board lots of the same company are counted once.
func DefaultAssets() []domain.Asset {
	return []domain.Asset{
		{
			ID:       "gold_18k",
			Symbol:   "gold_18k",
			Name:     "Gold 18K / 750",
			Category: domain.CategoryGold,
			SourceIDs: map[string]string{
				ProviderTGJU: "geram18",
			},
			Currency: "IRR",
			Unit:     "gram",
		},
		{
			ID:       "gold_24k",
			Symbol:   "gold_24k",
			Name:     "Gold 24K",
			Category: domain.CategoryGold,
			SourceIDs: map[string]string{
				ProviderTGJU: "geram24",
			},
			Currency: "IRR",
			Unit:     "gram",
		},
		{
			ID:       "gold_ounce",
			Symbol:   "gold_ounce",
			Name:     "Gold Ounce",
			Category: domain.CategoryGold,
			SourceIDs: map[string]string{
				ProviderTGJU: "ons",
			},
			Currency: "USD",
			Unit:     "ounce",
		},
		{
			ID:       "silver_999",
			Symbol:   "silver_999",
			Name:     "Silver 999",
			Category: domain.CategorySilver,
			SourceIDs: map[string]string{
				ProviderTGJU: "silver_999",
			},
			Currency: "IRR",
			Unit:     "gram",
		},
		{
			ID:       "silver_ounce",
			Symbol:   "silver_ounce",
			Name:     "Silver Ounce",
			Category: domain.CategorySilver,
			SourceIDs: map[string]string{
				ProviderTGJU: "silver",
			},
			Currency: "USD",
			Unit:     "ounce",
		},
		{
			ID:       "copper",
			Symbol:   "copper",
			Name:     "Copper",
			Category: domain.CategoryMetal,
			SourceIDs: map[string]string{
				ProviderTGJU: "basemetal-copper",
			},
			Currency: "USD",
			Unit:     "pound",
		},
		{
			ID:       "usd",
			Symbol:   "usd",
			Name:     "US Dollar Free Market",
			Category: domain.CategoryCurrency,
			SourceIDs: map[string]string{
				ProviderTGJU: "price_dollar_rl",
			},
			Currency: "IRR",
			Unit:     "banknote",
		},
		{
			ID:       "btc",
			Symbol:   "btc",
			Name:     "Bitcoin",
			Category: domain.CategoryCrypto,
			SourceIDs: map[string]string{
				ProviderTGJU: "crypto-bitcoin",
			},
			Currency: "USD",
			Unit:     "coin",
		},
		{
			ID:       "tse_index",
			Symbol:   "tse_index",
			Name:     "Tehran Stock Exchange Overall Index",
			Category: domain.CategoryIndex,
			SourceIDs: map[string]string{
				ProviderTGJU: "gc30",
			},
			Currency: "IRR",
			Unit:     "point",
		},
		{
			ID:       "sp500",
			Symbol:   "sp500",
			Name:     "S&P 500",
			Category: domain.CategoryIndex,
			SourceIDs: map[string]string{
				ProviderYahoo: "^GSPC",
			},
			Currency: "USD",
			Unit:     "point",
		},
		stockAsset("khodro", "ایران‌خودرو", "خودرو"),
		stockAsset("foolad", "فولاد مبارکه اصفهان", "فولاد"),
		stockAsset("shasta", "سرمایه‌گذاری تأمین اجتماعی", "شستا"),
		stockAsset("femeli", "ملی صنایع مس ایران", "فملي"),
		stockAsset("shabandar", "پالایش نفت بندرعباس", "شبندر"),
		stockAsset("shepna", "پالایش نفت اصفهان", "شپنا"),
		stockAsset("shetran", "پالایش نفت تهران", "شتران"),
		stockAsset("vemellat", "بانک ملت", "وبملت"),
		stockAsset("vetejarat", "بانک تجارت", "وتجارت"),
		stockAsset("vesaderat", "بانک صادرات ایران", "وبصادر"),
		stockAsset("vapars", "بانک پارسیان", "وپارس"),
		stockAsset("khasapa", "سایپا", "خساپا"),
		stockAsset("zob", "ذوب‌آهن اصفهان", "ذوب"),
		stockAsset("fakhuz", "فولاد خوزستان", "فخوز"),
		stockAsset("fars", "صنایع پتروشیمی خلیج فارس", "فارس"),
		stockAsset("rampena", "گروه مپنا", "رمپنا"),
		stockAsset("akhaber", "مخابرات ایران", "اخابر"),
		stockAsset("kchad", "معدنی و صنعتی چادرملو", "كچاد"),
		stockAsset("sepid", "سپید ماکیان", "سپید"),
		stockAsset("zkosar", "سرمایه‌گذاری کشاورزی کوثر", "زکوثر"),
		stockAsset("ktabas", "ذغال‌سنگ نگین طبس", "کطبس"),
		stockAsset("kparvar", "فرآوری زغال‌سنگ پروده طبس", "کپرور"),
		stockAsset("shsakht", "مهندسی و ساختمان صنایع نفت", "شساخت"),
		stockAsset("hafari", "حفاری شمال", "حفاری"),
		stockAsset("tasiko", "سرمایه‌گذاری صدرتأمین", "تاصیکو"),
		stockAsset("vamaaden", "توسعه معادن و فلزات", "ومعادن"),
		stockAsset("kansar", "معدن‌کاران نسوز", "کانسار"),
		stockAsset("kmaseh", "تأمین ماسه ریخته‌گری", "کماسه"),
		stockAsset("mohtasham", "نساجی هدیه البرز مشهد", "محتشم"),
		stockAsset("nakhris", "نخریسی و نساجی خسروی خراسان", "نخریس"),
		stockAsset("vmelli", "گروه صنعتی ملی", "وملی"),
		stockAsset("chkhazar", "صنایع چوب خزر کاسپین", "چخزر"),
		stockAsset("chnopa", "نئوپان ۲۲ بهمن", "چنوپا"),
		stockAsset("chap", "چاپ و بسته‌بندی آسان قزوین", "چاپ"),
		stockAsset("kolan", "کولان سل", "کولان"),
		stockAsset("chafst", "افست", "چافست"),
		stockAsset("pyazd", "لاستیک یزد", "پیزد"),
		stockAsset("pkavir", "کویر تایر", "پکویر"),
		stockAsset("ako", "تولیدی اشجع باتری", "آکو"),
		stockAsset("madira", "صنایع مادیران", "مادیرا"),
		stockAsset("farak", "ماشین‌سازی اراک", "فاراک"),
		stockAsset("fama", "صنعتی آما", "فاما"),
		stockAsset("entekhab", "گروه انتخاب الکترونیک آرمان", "انتخاب"),
		stockAsset("tayra", "تراکتورسازی ایران", "تایرا"),
		stockAsset("btrans", "ایران‌ترانسفو", "بترانس"),
		stockAsset("bswitch", "پارس‌سویچ", "بسویچ"),
		stockAsset("lpars", "پارس الکتریک", "لپارس"),
		stockAsset("lpayam", "گسترش صنایع پیام", "لپیام"),
		stockAsset("neyshekar", "توسعه نیشکر و صنایع جانبی", "نیشکر"),
		stockAsset("ghhokmat", "قند هکمتان", "قهکمت"),
		stockAsset("vghadir", "سرمایه‌گذاری غدیر", "وغدیر"),
		stockAsset("mobin", "مبین انرژی خلیج فارس", "مبین"),
		stockAsset("bfajr", "فجر انرژی خلیج فارس", "بفجر"),
		stockAsset("abasia", "مهندسی توسعه آب آسیا", "آب"),
		stockAsset("ghkurosh", "صنعت غذایی کوروش", "غکورش"),
		stockAsset("ghbehshahr", "صنعتی بهشهر", "غبشهر"),
		stockAsset("tipiko", "سرمایه‌گذاری دارویی تأمین", "تیپیکو"),
		stockAsset("vapakhsh", "داروپخش", "وپخش"),
		stockAsset("taban", "گروه پتروشیمی تابان فردا", "تابان"),
		stockAsset("khsadra", "صنعتی دریایی ایران", "خصدرا"),
		stockAsset("balas", "مهندسی ساختمان تأسیسات راه‌آهن", "بالاس"),
		stockAsset("bmila", "سرمایه‌گذاری میلاد پارس", "بمیلا"),
		stockAsset("ofogh", "فروشگاه‌های زنجیره‌ای افق کوروش", "افق"),
		stockAsset("ghasem", "قاسم ایران", "قاسم"),
		stockAsset("ksaveh", "صنایع کاشی و سرامیک سینا", "کساوه"),
		stockAsset("kperspolis", "مجتمع کاشی و سنگ پرسپولیس یزد", "کپرسپولیس"),
		stockAsset("sita", "سرمایه‌گذاری سیمان تأمین", "سیتا"),
		stockAsset("sfars", "سیمان فارس و خوزستان", "سفارس"),
		stockAsset("kpashir", "پشم‌شیشه ایران", "کپشیر"),
		stockAsset("khamedan", "شیشه همدان", "کهمدا"),
		stockAsset("samga", "گروه سرمایه‌گذاری میراث فرهنگی", "سمگا"),
		stockAsset("goshan", "توسعه بین‌المللی پدیده شاندیز", "گشان"),
		stockAsset("saba", "گروه مالی صبا تأمین", "صبا"),
		stockAsset("vkharazm", "سرمایه‌گذاری خوارزمی", "وخارزم"),
		stockAsset("vshahr", "بانک شهر", "وشهر"),
		stockAsset("valnovin", "لیزینگ اقتصاد نوین", "ولنوین"),
		stockAsset("valbahman", "بهمن لیزینگ", "ولبهمن"),
		stockAsset("hkeshti", "کشتیرانی جمهوری اسلامی ایران", "حکشتی"),
		stockAsset("hfars", "حمل‌ونقل بین‌المللی خلیج فارس", "حفارس"),
		stockAsset("hkhazar", "کشتیرانی دریای خزر", "حخزر"),
		stockAsset("hamrah", "شرکت ارتباطات سیار ایران", "همراه"),
		stockAsset("bpas", "بیمه پاسارگاد", "بپاس"),
		stockAsset("vaafari", "بیمه کارآفرین", "وآفری"),
		stockAsset("kala", "بورس کالای ایران", "کالا"),
		stockAsset("lotus", "تأمین سرمایه لوتوس پارسیان", "لوتوس"),
		stockAsset("spahran", "توسعه ساختمان سپهر تهران", "ثپهران"),
		stockAsset("samid", "توسعه و عمران امید", "ثامید"),
		stockAsset("khbazres", "بازرسی مهندسی و صنعتی ایران", "خبازرس"),
		stockAsset("system", "همکاران سیستم", "سیستم"),
		stockAsset("ranfor", "خدمات انفورماتیک", "رانفور"),
		stockAsset("asiatech", "انتقال داده‌های آسیاتک", "اسیاتک"),
		stockAsset("hiweb", "داده‌گستر عصر نوین (های‌وب)", "هایوب"),
		stockAsset("fakoor", "مهندسی فکور صنعت تهران", "فکور"),
		stockAsset("vhonar", "گروه توسعه هنر ایران", "وهنر"),
		stockAsset("persepolis", "پرسپولیس", "پرسپولیس"),
		stockAsset("esteghlal", "استقلال", "استقلال"),
	}
}

func stockAsset(symbol, name, ticker string) domain.Asset {
	return domain.Asset{
		ID:       symbol,
		Symbol:   symbol,
		Name:     name,
		Category: domain.CategoryStock,
		SourceIDs: map[string]string{
			ProviderTSETMC: ticker,
		},
		Currency: "IRR",
		Unit:     "share",
	}
}

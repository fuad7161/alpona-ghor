package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"os"
	"path"
	"path/filepath"

	"github.com/jackc/pgx/v5"
	"golang.org/x/sync/errgroup"
)

// Where the first version of the API kept its product list.
const oldCatalogKey = "catalog/products.json"

type seedProduct struct {
	ID, Name, NameEn, Category string
	Price, OldPrice            int
	Badge                      string
	InStock                    *bool // missing means in stock
	Hidden                     bool
	Images                     []string
	Video, Fabric              string
	Sizes, Colors              []string
	Description                string
	Tags                       []string
	Care                       string
}

type seedSite struct {
	BrandBn, BrandEn, Tagline, SiteURL, Phone, PhoneIntl, Whatsapp, FacebookPage, Email, Address, City, Country string
	Currency, CurrencyCode, DeliveryNote                                                                        string
	SEO                                                                                                         struct{ Title, Description, ShopTitle, ShopDescription, Image string }
	Categories                                                                                                  []struct{ ID, Name, NameEn, Note, Price, Image, Description string }
}

// importSeed fills an empty database: products, collections, slides and settings.
// Products come from the bucket if the first version of the API already put them
// there; otherwise from seed/products.json. Pictures are uploaded from seed/.
func importSeed(ctx context.Context, db *DB, files Storage, dir string) error {
	products, err := db.Products(ctx)
	if err != nil {
		return err
	}
	cats, err := db.Categories(ctx)
	if err != nil {
		return err
	}
	if len(products)+len(cats) > 0 {
		return errors.New("the shop already has content; import is only for the first setup")
	}

	// Upload six files at a time. Every file goes to a fixed name, so running a failed import again is safe.
	jobs, uploads := errgroup.WithContext(ctx)
	jobs.SetLimit(6)
	upload := func(name, folder string) string {
		if name == "" {
			return ""
		}
		key := folder + "/" + path.Base(name)
		jobs.Go(func() error {
			if err := uploadFile(uploads, files, key, filepath.Join(dir, filepath.FromSlash(name))); err != nil {
				return fmt.Errorf("%s: %w", name, err)
			}
			log.Printf("uploaded %s", key)
			return nil
		})
		return key
	}

	var site seedSite
	if err := readJSONFile(filepath.Join(dir, "site.json"), &site); err != nil {
		return err
	}
	seeds, inBucket, err := seedProducts(ctx, files, dir)
	if err != nil {
		return err
	}
	if inBucket {
		log.Printf("using the %d products and photos already in the bucket", len(seeds))
	} else {
		for i := range seeds {
			for n, image := range seeds[i].Images {
				seeds[i].Images[n] = upload(image, "products/"+seeds[i].ID)
			}
		}
	}

	settings := map[string]string{
		"brand_bn": site.BrandBn, "brand_en": site.BrandEn, "tagline": site.Tagline, "site_url": site.SiteURL,
		"phone": site.Phone, "phone_intl": site.PhoneIntl, "whatsapp": site.Whatsapp, "facebook_page": site.FacebookPage,
		"email": site.Email, "address": site.Address, "city": site.City, "country": site.Country,
		"currency": site.Currency, "currency_code": site.CurrencyCode, "delivery_note": site.DeliveryNote,
		"seo_title": site.SEO.Title, "seo_description": site.SEO.Description,
		"seo_shop_title": site.SEO.ShopTitle, "seo_shop_description": site.SEO.ShopDescription,
		"story_video":  upload("videos/alpona-ghor-showcase.mp4", "site"),
		"story_poster": upload("videos/alpona-ghor-showcase-poster.jpg", "site"),
		"gif_image":    upload("images/gifs/new-collection.gif", "site"),
	}
	var newCats []Category
	for _, c := range site.Categories {
		newCats = append(newCats, Category{ID: c.ID, Name: c.Name, NameEn: c.NameEn, Note: c.Note, PriceText: c.Price, Image: upload(c.Image, "site"), Description: c.Description})
	}
	var slides []Slide
	for _, s := range defaultSlides {
		s.Image = upload(s.Image, "site")
		slides = append(slides, s)
	}
	if err := jobs.Wait(); err != nil {
		return err
	}

	defaults := defaultSettings()
	err = pgx.BeginFunc(ctx, db, func(tx pgx.Tx) error {
		for key, v := range settings {
			if v != defaults[key] {
				if err := saveSetting(ctx, tx, key, v); err != nil {
					return err
				}
			}
		}
		for _, c := range newCats {
			if err := insertCategory(ctx, tx, c); err != nil {
				return fmt.Errorf("collection %s: %w", c.ID, err)
			}
		}
		for _, p := range seeds {
			if err := insertProduct(ctx, tx, Product{
				ID: p.ID, Name: p.Name, NameEn: p.NameEn, Category: p.Category, Price: p.Price, OldPrice: p.OldPrice, Badge: p.Badge,
				InStock: p.InStock == nil || *p.InStock, Hidden: p.Hidden, Images: p.Images, Video: p.Video, Fabric: p.Fabric,
				Sizes: p.Sizes, Colors: p.Colors, Description: p.Description, Tags: p.Tags, Care: p.Care,
			}, false); err != nil {
				return fmt.Errorf("product %s: %w", p.ID, err)
			}
		}
		for _, s := range slides {
			if err := insertSlide(ctx, tx, s); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		return err
	}
	log.Printf("done: %d products, %d collections, %d slides", len(seeds), len(newCats), len(slides))
	return nil
}

func seedProducts(ctx context.Context, files Storage, dir string) (list []seedProduct, inBucket bool, err error) {
	f, err := files.Get(ctx, oldCatalogKey)
	if err == nil {
		defer f.Close()
		if err := decode(json.NewDecoder(f), &list); err != nil {
			return nil, false, fmt.Errorf("%s: %w", oldCatalogKey, err)
		}
		if len(list) > 0 {
			return list, true, nil
		}
	} else if !errors.Is(err, errNotFound) {
		return nil, false, fmt.Errorf("read the bucket: %w", err)
	}
	return list, false, readJSONFile(filepath.Join(dir, "products.json"), &list)
}

func readJSONFile(name string, v any) error {
	data, err := os.ReadFile(name)
	if err != nil {
		return err
	}
	if err := decode(json.NewDecoder(bytes.NewReader(data)), v); err != nil {
		return fmt.Errorf("%s: %w", name, err)
	}
	return nil
}

func decode(d *json.Decoder, v any) error {
	d.DisallowUnknownFields() // stop rather than silently lose a field
	return d.Decode(v)
}

func uploadFile(ctx context.Context, files Storage, key, name string) error {
	f, err := os.Open(name)
	if err != nil {
		return err
	}
	defer f.Close()
	info, err := f.Stat()
	if err != nil {
		return err
	}
	contentType, err := detectType(f)
	if err != nil {
		return err
	}
	return files.Put(ctx, key, contentType, f, info.Size())
}

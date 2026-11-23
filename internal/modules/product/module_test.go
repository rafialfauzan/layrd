package product

import (
	"strings"
	"sync"
	"testing"

	"gorm.io/gorm/schema"
)

func TestProductSchemaConstraintsAndIndexes(t *testing.T) {
	parsed, err := schema.Parse(&Product{}, &sync.Map{}, schema.NamingStrategy{})
	if err != nil {
		t.Fatalf("schema.Parse(&Product{}) error = %v", err)
	}

	if parsed.Table != "products" {
		t.Fatalf("table = %q, want %q", parsed.Table, "products")
	}

	for _, col := range []string{"name", "price", "stock", "created_at", "updated_at"} {
		field, ok := parsed.FieldsByDBName[col]
		if !ok {
			t.Fatalf("missing column %q in products schema", col)
		}
		if !field.NotNull {
			t.Errorf("column %q NotNull = false, want true", col)
		}
	}

	if skuField := parsed.FieldsByDBName["sku"]; skuField == nil || skuField.NotNull {
		t.Fatalf("sku column should exist and remain nullable for optional SKU")
	}

	checks := parsed.ParseCheckConstraints()
	for _, name := range []string{
		"chk_products_name_not_empty",
		"chk_products_sku_not_empty",
		"chk_products_price_non_negative",
		"chk_products_stock_non_negative",
	} {
		if _, ok := checks[name]; !ok {
			t.Errorf("missing check constraint %q", name)
		}
	}

	indexes := parsed.ParseIndexes()
	for _, want := range []struct {
		name  string
		class string
	}{
		{name: "idx_products_name", class: ""},
		{name: "idx_products_sku", class: "UNIQUE"},
	} {
		idx, ok := indexes[want.name]
		if !ok {
			t.Errorf("missing index %q", want.name)
			continue
		}
		if idx.Class != want.class {
			t.Errorf("index %q class = %q, want %q", want.name, idx.Class, want.class)
		}
	}
}

func TestInitialSeedProductsMeetConstraints(t *testing.T) {
	samples := initialSeedProducts()
	if len(samples) == 0 {
		t.Fatal("initialSeedProducts() returned empty slice")
	}

	seenSKU := make(map[string]struct{}, len(samples))
	for _, item := range samples {
		if strings.TrimSpace(item.Name) == "" {
			t.Errorf("seed product has empty name: %#v", item)
		}
		if item.Price < 0 {
			t.Errorf("seed product %q has negative price: %v", item.Name, item.Price)
		}
		if item.Stock < 0 {
			t.Errorf("seed product %q has negative stock: %d", item.Name, item.Stock)
		}
		if item.SKU != nil {
			sku := strings.TrimSpace(*item.SKU)
			if sku == "" {
				t.Errorf("seed product %q has blank non-nil SKU", item.Name)
			}
			if _, dup := seenSKU[sku]; dup {
				t.Errorf("duplicate seed SKU %q", sku)
			}
			seenSKU[sku] = struct{}{}
		}
	}
}

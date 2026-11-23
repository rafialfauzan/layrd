package sales

import (
	"sync"
	"testing"

	"gorm.io/gorm/schema"
)

func TestSaleSchemaConstraintsForeignKeysAndIndexes(t *testing.T) {
	parsed, err := schema.Parse(&Sale{}, &sync.Map{}, schema.NamingStrategy{})
	if err != nil {
		t.Fatalf("schema.Parse(&Sale{}) error = %v", err)
	}

	if parsed.Table != "sales" {
		t.Fatalf("table = %q, want %q", parsed.Table, "sales")
	}

	for _, col := range []string{"user_id", "product_id", "quantity", "unit_price", "created_at"} {
		field, ok := parsed.FieldsByDBName[col]
		if !ok {
			t.Fatalf("missing column %q in sales schema", col)
		}
		if !field.NotNull {
			t.Errorf("column %q NotNull = false, want true", col)
		}
	}

	checks := parsed.ParseCheckConstraints()
	for _, name := range []string{
		"chk_sales_quantity_positive",
		"chk_sales_unit_price_non_negative",
	} {
		if _, ok := checks[name]; !ok {
			t.Errorf("missing check constraint %q", name)
		}
	}

	indexes := parsed.ParseIndexes()
	for _, name := range []string{"idx_sales_user_id", "idx_sales_product_id", "idx_sales_created_at"} {
		if _, ok := indexes[name]; !ok {
			t.Errorf("missing index %q", name)
		}
	}

	for _, wantRel := range []struct {
		relName  string
		refTable string
	}{
		{relName: "User", refTable: "users"},
		{relName: "Product", refTable: "products"},
	} {
		rel, ok := parsed.Relationships.Relations[wantRel.relName]
		if !ok {
			t.Fatalf("missing relationship %q on Sale", wantRel.relName)
		}
		constraint := rel.ParseConstraint()
		if constraint == nil {
			t.Fatalf("relationship %q has nil FK constraint", wantRel.relName)
		}
		if constraint.ReferenceSchema == nil || constraint.ReferenceSchema.Table != wantRel.refTable {
			t.Errorf("relationship %q references %v, want table %q", wantRel.relName, constraint.ReferenceSchema, wantRel.refTable)
		}
		if constraint.OnUpdate != "CASCADE" || constraint.OnDelete != "RESTRICT" {
			t.Errorf("relationship %q FK actions = (OnUpdate=%q, OnDelete=%q), want (CASCADE, RESTRICT)",
				wantRel.relName, constraint.OnUpdate, constraint.OnDelete)
		}
	}
}

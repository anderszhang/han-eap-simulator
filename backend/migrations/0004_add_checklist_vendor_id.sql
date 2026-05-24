ALTER TABLE checklists ADD COLUMN vendor_id INTEGER REFERENCES vendors(id);

UPDATE checklists
SET vendor_id = (
    SELECT id
    FROM vendors
    WHERE vendors.name = checklists.vendor
    LIMIT 1
)
WHERE vendor_id IS NULL
  AND COALESCE(vendor, '') != '';

UPDATE checklists
SET vendor_id = (
    SELECT MIN(em.vendor_id)
    FROM equipment_models em
    WHERE em.name = checklists.model
    GROUP BY em.name
    HAVING COUNT(DISTINCT em.vendor_id) = 1
)
WHERE vendor_id IS NULL
  AND EXISTS (
      SELECT 1
      FROM equipment_models em
      WHERE em.name = checklists.model
      GROUP BY em.name
      HAVING COUNT(DISTINCT em.vendor_id) = 1
  );

CREATE INDEX IF NOT EXISTS idx_checklists_vendor_id ON checklists(vendor_id);

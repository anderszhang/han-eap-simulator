package service

import (
	"database/sql"
	"fmt"
	"strings"

	"hh_eap_simualator/models"
	"hh_eap_simualator/repository"
)

type SMLGenerator struct {
	checklistRepo *repository.ChecklistRepository
	smlRepo       *repository.SMLRepository
}

func NewSMLGenerator(db *sql.DB) *SMLGenerator {
	return &SMLGenerator{
		checklistRepo: repository.NewChecklistRepository(db),
		smlRepo:       repository.NewSMLRepository(db),
	}
}

func (g *SMLGenerator) Generate(checklistID int, folderName string, sourceFolder string, force bool, userID int) (int64, error) {
	sourceID, exists, err := g.smlRepo.FindRootFolder(sourceFolder)
	if err != nil {
		return 0, fmt.Errorf("find source folder: %w", err)
	}
	if !exists {
		return 0, fmt.Errorf("source folder '%s' not found", sourceFolder)
	}

	targetID, targetExists, err := g.smlRepo.FindRootFolder(folderName)
	if err != nil {
		return 0, fmt.Errorf("check target folder: %w", err)
	}
	if targetExists {
		if !force {
			return 0, fmt.Errorf("folder '%s' already exists", folderName)
		}
		if err := g.smlRepo.DeleteFolderTree(targetID); err != nil {
			return 0, fmt.Errorf("delete existing folder: %w", err)
		}
	}

	ceids, err := g.checklistRepo.GetCEIDs(checklistID)
	if err != nil {
		return 0, fmt.Errorf("load CEIDs: %w", err)
	}
	rptids, err := g.checklistRepo.GetRPTIDs(checklistID)
	if err != nil {
		return 0, fmt.Errorf("load RPTIDs: %w", err)
	}
	vids, err := g.checklistRepo.GetVIDs(checklistID)
	if err != nil {
		return 0, fmt.Errorf("load VIDs: %w", err)
	}

	cl, err := g.checklistRepo.GetByID(checklistID, userID)
	if err != nil {
		return 0, fmt.Errorf("load checklist: %w", err)
	}

	vidByName := make(map[string]int)
	for _, v := range vids {
		vidByName[v.Name] = v.VID
	}
	rptidByName := make(map[string]int)
	for _, r := range rptids {
		rptidByName[r.Name] = r.RPTID
	}

	ceidType := ifEmpty(cl.CEIDType, "U4")
	rptidType := ifEmpty(cl.RPTIDType, "U4")
	vidType := ifEmpty(cl.VIDType, "U4")

	rootID, err := g.smlRepo.Create(userID, &models.SMLNodeRequest{
		Type:     "folder",
		Name:     folderName,
		NodeType: "HOST",
	})
	if err != nil {
		return 0, fmt.Errorf("create root folder: %w", err)
	}
	targetRoot := int(rootID)

	if err := g.smlRepo.CopyFolderTree(sourceID, targetRoot, "Recipe", userID); err != nil {
		return 0, fmt.Errorf("copy source tree: %w", err)
	}

	drID, found, err := g.smlRepo.FindChildFolder(targetRoot, "DynamicReport")
	if err != nil {
		return 0, fmt.Errorf("find DynamicReport folder: %w", err)
	}
	if !found {
		return 0, fmt.Errorf("DynamicReport folder not found in source tree")
	}

	type fileDef struct {
		name    string
		content string
	}
	files := []fileDef{
		{"S2F37 Enable Event", buildS2F37Enable(ceids, ceidType)},
		{"S2F37 Enable All Event", buildS2F37Enable(ceids, ceidType)},
		{"S2F37 Disable Event", buildS2F37Disable(ceids, ceidType)},
		{"S2F37 Disable All Event", buildS2F37Disable(ceids, ceidType)},
		{"S2F33 Define Report", buildS2F33(rptids, vidByName, rptidType, vidType, true)},
		{"S2F33 Undefine Report", buildS2F33(rptids, vidByName, rptidType, vidType, false)},
		{"S2F35 Link Report", buildS2F35(ceids, rptidByName, ceidType, rptidType, true)},
		{"S2F35 Delink Report", buildS2F35(ceids, rptidByName, ceidType, rptidType, false)},
	}

	for _, f := range files {
		_, err := g.smlRepo.Create(userID, &models.SMLNodeRequest{
			Type:     "sml",
			Name:     f.name,
			ParentID: &drID,
			Content:  f.content,
		})
		if err != nil {
			return 0, fmt.Errorf("create %s: %w", f.name, err)
		}
	}

	return rootID, nil
}

func indent(n int) string { return strings.Repeat("\t", n) }
func ifEmpty(s, def string) string {
	if s == "" {
		return def
	}
	return s
}

func buildS2F37Enable(ceids []models.ChecklistCEID, ceidType string) string {
	var b strings.Builder
	b.WriteString("S2F37 W\n<L\n")
	b.WriteString(indent(1) + "<Bool True>\n")
	b.WriteString(indent(1) + "<L\n")
	for _, c := range ceids {
		b.WriteString(fmt.Sprintf(indent(2)+"<"+ceidType+" %d>\n", c.CEID))
	}
	b.WriteString(indent(1) + ">\n")
	b.WriteString(">.")
	return b.String()
}

func buildS2F37Disable(ceids []models.ChecklistCEID, ceidType string) string {
	var b strings.Builder
	b.WriteString("S2F37 W\n<L\n")
	b.WriteString(indent(1) + "<Bool False>\n")
	b.WriteString(indent(1) + "<L\n")
	for _, c := range ceids {
		b.WriteString(fmt.Sprintf(indent(2)+"<"+ceidType+" %d>\n", c.CEID))
	}
	b.WriteString(indent(1) + ">\n")
	b.WriteString(">.")
	return b.String()
}

func buildS2F33(rptids []models.ChecklistRPTID, vidByName map[string]int, rptidType, vidType string, define bool) string {
	var b strings.Builder
	b.WriteString("S2F33 W\n<L\n")
	b.WriteString(indent(1) + "<U4 0>\n")
	b.WriteString(indent(1) + "<L\n")
	for _, r := range rptids {
		b.WriteString(indent(2) + "<L\n")
		b.WriteString(fmt.Sprintf(indent(3)+"<"+rptidType+" %d>\n", r.RPTID))
		b.WriteString(indent(3) + "<L\n")
		if define {
			for _, vn := range parseNames(r.Links) {
				if vid, ok := vidByName[vn]; ok {
					b.WriteString(fmt.Sprintf(indent(4)+"<"+vidType+" %d>\n", vid))
				}
			}
		}
		b.WriteString(indent(3) + ">\n")
		b.WriteString(indent(2) + ">\n")
	}
	b.WriteString(indent(1) + ">\n")
	b.WriteString(">.")
	return b.String()
}

func buildS2F35(ceids []models.ChecklistCEID, rptidByName map[string]int, ceidType, rptidType string, link bool) string {
	var b strings.Builder
	b.WriteString("S2F35 W\n<L\n")
	b.WriteString(indent(1) + "<U4 0>\n")
	b.WriteString(indent(1) + "<L\n")
	for _, c := range ceids {
		b.WriteString(indent(2) + "<L\n")
		b.WriteString(fmt.Sprintf(indent(3)+"<"+ceidType+" %d>\n", c.CEID))
		b.WriteString(indent(3) + "<L\n")
		if link {
			for _, rn := range parseNames(c.Links) {
				if rptid, ok := rptidByName[rn]; ok {
					b.WriteString(fmt.Sprintf(indent(4)+"<"+rptidType+" %d>\n", rptid))
				}
			}
		}
		b.WriteString(indent(3) + ">\n")
		b.WriteString(indent(2) + ">\n")
	}
	b.WriteString(indent(1) + ">\n")
	b.WriteString(">.")
	return b.String()
}

func parseNames(s string) []string {
	if s == "" {
		return nil
	}
	parts := strings.Split(s, ",")
	var result []string
	for _, p := range parts {
		p = strings.TrimSpace(p)
		if p != "" {
			result = append(result, p)
		}
	}
	return result
}

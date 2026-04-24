package lib

// Update: Structure for update records
type Update struct {
	Bundles             string `json:"bundles"`
	ClassificationTitle string `json:"classification_title"`
	CompanyTitle        string `json:"company_title"`
	Description         string `json:"description"`
	InstallBehavior     string `json:"install_behavior"`
	IsBeta              string `json:"is_beta"`
	IsBundled           string `json:"is_bundled"`
	IsPublic            string `json:"is_public"`
	IsSuperseded        string `json:"is_superseded"`
	Kb                  string `json:"kb"`
	Language            string `json:"language"`
	Arch                string `json:"arch"`
	MoreInfoUrl         string `json:"more_info_url"`
	MsrcSeverity        string `json:"msrc_severity"`
	ProductFamilyTitle  string `json:"product_family_title"`
	ProductTitle        string `json:"product_title"`
	PublicationState    string `json:"publication_state"`
	Readiness           string `json:"readiness"`
	Supersedes          string `json:"supersedes"`
	SupportUrl          string `json:"support_url"`
	UninstallBehavior   string `json:"uninstall_behavior"`
	UninstallNotes      string `json:"uninstall_notes"`
	UpdateCreationDate  string `json:"update_creation_date"`
	UpdateRevision      string `json:"update_revision"`
	UpdateTitle         string `json:"update_title"`
	UpdateType          string `json:"update_type"`
	UpdateUid           string `json:"update_uid"`
}

// Classification: Structure for classification records
type Classification struct {
	ClassificationUid      string `json:"classification_uid"`
	ClassificationRevision string `json:"classification_revision"`
	ClassificationTitle    string `json:"classification_title"`
}

// Product: Structure for product records
type Product struct {
	ProductUid      string `json:"product_uid"`
	ProductRevision string `json:"product_revision"`
	ProductTitle    string `json:"product_title"`
}

// ProductFamily: Structure for product family records
type ProductFamily struct {
	ProductFamilyUid      string `json:"product_family_uid"`
	ProductFamilyRevision string `json:"product_family_revision"`
	ProductFamilyTitle    string `json:"product_family_title"`
}

//UpdateSupersede: Structure for superseded update records
type UpdateSupersede struct {
	UpdateUid          string `json:"update_uid"`
	UpdateTitle        string `json:"update_title"`
	UpdateCreationDate string `json:"update_creation_date"`
	ProductTitle       string `json:"product_title"`
	IsSuperseded       string `json:"is_superseded"`
	SuperUpdateUid     string `json:"super_uid"`
	SuperTitle         string `json:"super_title"`
	SuperCreationDate  string `json:"super_creation_date"`
	SuperProductTitle  string `json:"super_product_title"`
	SuperIsSuperseded  string `json:"super_is_superseded"`
}

// Cve: Structure for cve records
type Cve struct {
	Cve                   string `json:"cve"`
	CveTitle              string `json:"cve_title"`
	UpdateUid             string `json:"update_uid"`
	Cvssv3BaseScore       string `json:"cvssv3_base_score"`
	Cvssv3TemporalScore   string `json:"cvssv3_temporal_score"`
    Cvssv3Vector          string `json:"cvssv3_vector"`
	UpdateTitle           string `json:"update_title"`
	Kb                    string `json:"kb"`
	ProductTitle          string `json:"product_title"`
	ProductFamilyTitle    string `json:"product_family_title"`
	ClassificationTitle   string `json:"classification_title"`
	MsrcSeverity          string `json:"msrc_severity"`
	Arch                  string `json:"arch"`
	IsInFile              string `json:"is_in_file"`
	IsSuperseded          string `json:"is_superseded"`
	LatestSupersessionUid string `json:"latest_supersession_uid"`
}

// wConfig: wsusscn2cli config file
type wConfig struct {
	ApiServer string `json:"api_server"`
	ApiPort   string `json:"api_port"`
	ApiKey    string `json:"api_key"`
}

package provider

type ProviderAttrMapping struct {
	ProviderName        string
	AttrIDMapping       map[string]string
	AttrNameMapping     map[string]string
	AttrDataTypeMapping map[string]string
}

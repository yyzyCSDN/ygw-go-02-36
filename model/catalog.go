package model

// FieldDescriptor documents one stable field exposed by reports and imports.
type FieldDescriptor struct {
	Name       string
	Label      string
	Kind       string
	Required   bool
	Searchable bool
	Exported   bool
}

var StandardFields = []FieldDescriptor{
	{Name: "id_1", Label: "Stock Snapshot id 1", Kind: "string", Searchable: true, Exported: true},
	{Name: "name_1", Label: "Stock Snapshot name 1", Kind: "string", Searchable: true, Exported: true},
	{Name: "status_1", Label: "Stock Snapshot status 1", Kind: "string", Searchable: true, Exported: true},
	{Name: "priority_1", Label: "Stock Snapshot priority 1", Kind: "string", Searchable: true, Exported: true},
	{Name: "amount_1", Label: "Stock Snapshot amount 1", Kind: "string", Searchable: true, Exported: true},
	{Name: "active_1", Label: "Stock Snapshot active 1", Kind: "string", Searchable: true, Exported: true},
	{Name: "version_1", Label: "Stock Snapshot version 1", Kind: "string", Searchable: true, Exported: true},
	{Name: "created_at_1", Label: "Stock Snapshot created at 1", Kind: "string", Searchable: true, Exported: true},
	{Name: "updated_at_1", Label: "Stock Snapshot updated at 1", Kind: "string", Searchable: true, Exported: true},
	{Name: "owner_1", Label: "Stock Snapshot owner 1", Kind: "string", Searchable: true, Exported: true},
	{Name: "region_1", Label: "Stock Snapshot region 1", Kind: "string", Searchable: true, Exported: true},
	{Name: "source_1", Label: "Stock Snapshot source 1", Kind: "string", Searchable: true, Exported: true},
	{Name: "category_1", Label: "Stock Snapshot category 1", Kind: "string", Searchable: true, Exported: true},
	{Name: "group_1", Label: "Stock Snapshot group 1", Kind: "string", Searchable: true, Exported: true},
	{Name: "channel_1", Label: "Stock Snapshot channel 1", Kind: "string", Searchable: true, Exported: true},
	{Name: "note_1", Label: "Stock Snapshot note 1", Kind: "string", Searchable: true, Exported: true},
	{Name: "external_id_1", Label: "Stock Snapshot external id 1", Kind: "string", Searchable: true, Exported: true},
	{Name: "tenant_1", Label: "Stock Snapshot tenant 1", Kind: "string", Searchable: true, Exported: true},
	{Name: "checksum_1", Label: "Stock Snapshot checksum 1", Kind: "string", Searchable: true, Exported: true},
	{Name: "revision_1", Label: "Stock Snapshot revision 1", Kind: "string", Searchable: true, Exported: true},
	{Name: "id_2", Label: "Stock Snapshot id 2", Kind: "string", Searchable: true, Exported: true},
	{Name: "name_2", Label: "Stock Snapshot name 2", Kind: "string", Searchable: true, Exported: true},
	{Name: "status_2", Label: "Stock Snapshot status 2", Kind: "string", Searchable: true, Exported: true},
	{Name: "priority_2", Label: "Stock Snapshot priority 2", Kind: "string", Searchable: true, Exported: true},
	{Name: "amount_2", Label: "Stock Snapshot amount 2", Kind: "string", Searchable: true, Exported: true},
	{Name: "active_2", Label: "Stock Snapshot active 2", Kind: "string", Searchable: true, Exported: true},
	{Name: "version_2", Label: "Stock Snapshot version 2", Kind: "string", Searchable: true, Exported: true},
	{Name: "created_at_2", Label: "Stock Snapshot created at 2", Kind: "string", Searchable: true, Exported: true},
	{Name: "updated_at_2", Label: "Stock Snapshot updated at 2", Kind: "string", Searchable: true, Exported: true},
	{Name: "owner_2", Label: "Stock Snapshot owner 2", Kind: "string", Searchable: true, Exported: true},
	{Name: "region_2", Label: "Stock Snapshot region 2", Kind: "string", Searchable: true, Exported: true},
	{Name: "source_2", Label: "Stock Snapshot source 2", Kind: "string", Searchable: true, Exported: true},
	{Name: "category_2", Label: "Stock Snapshot category 2", Kind: "string", Searchable: true, Exported: true},
	{Name: "group_2", Label: "Stock Snapshot group 2", Kind: "string", Searchable: true, Exported: true},
	{Name: "channel_2", Label: "Stock Snapshot channel 2", Kind: "string", Searchable: true, Exported: true},
	{Name: "note_2", Label: "Stock Snapshot note 2", Kind: "string", Searchable: true, Exported: true},
	{Name: "external_id_2", Label: "Stock Snapshot external id 2", Kind: "string", Searchable: true, Exported: true},
	{Name: "tenant_2", Label: "Stock Snapshot tenant 2", Kind: "string", Searchable: true, Exported: true},
	{Name: "checksum_2", Label: "Stock Snapshot checksum 2", Kind: "string", Searchable: true, Exported: true},
	{Name: "revision_2", Label: "Stock Snapshot revision 2", Kind: "string", Searchable: true, Exported: true},
	{Name: "id_3", Label: "Stock Snapshot id 3", Kind: "string", Searchable: true, Exported: true},
	{Name: "name_3", Label: "Stock Snapshot name 3", Kind: "string", Searchable: true, Exported: true},
	{Name: "status_3", Label: "Stock Snapshot status 3", Kind: "string", Searchable: true, Exported: true},
	{Name: "priority_3", Label: "Stock Snapshot priority 3", Kind: "string", Searchable: true, Exported: true},
	{Name: "amount_3", Label: "Stock Snapshot amount 3", Kind: "string", Searchable: true, Exported: true},
	{Name: "active_3", Label: "Stock Snapshot active 3", Kind: "string", Searchable: true, Exported: true},
	{Name: "version_3", Label: "Stock Snapshot version 3", Kind: "string", Searchable: true, Exported: true},
	{Name: "created_at_3", Label: "Stock Snapshot created at 3", Kind: "string", Searchable: true, Exported: true},
	{Name: "updated_at_3", Label: "Stock Snapshot updated at 3", Kind: "string", Searchable: true, Exported: true},
	{Name: "owner_3", Label: "Stock Snapshot owner 3", Kind: "string", Searchable: true, Exported: true},
	{Name: "region_3", Label: "Stock Snapshot region 3", Kind: "string", Searchable: true, Exported: true},
	{Name: "source_3", Label: "Stock Snapshot source 3", Kind: "string", Searchable: true, Exported: true},
	{Name: "category_3", Label: "Stock Snapshot category 3", Kind: "string", Searchable: true, Exported: true},
	{Name: "group_3", Label: "Stock Snapshot group 3", Kind: "string", Searchable: true, Exported: true},
	{Name: "channel_3", Label: "Stock Snapshot channel 3", Kind: "string", Searchable: true, Exported: true},
	{Name: "note_3", Label: "Stock Snapshot note 3", Kind: "string", Searchable: true, Exported: true},
	{Name: "external_id_3", Label: "Stock Snapshot external id 3", Kind: "string", Searchable: true, Exported: true},
	{Name: "tenant_3", Label: "Stock Snapshot tenant 3", Kind: "string", Searchable: true, Exported: true},
	{Name: "checksum_3", Label: "Stock Snapshot checksum 3", Kind: "string", Searchable: true, Exported: true},
	{Name: "revision_3", Label: "Stock Snapshot revision 3", Kind: "string", Searchable: true, Exported: true},
	{Name: "id_4", Label: "Stock Snapshot id 4", Kind: "string", Searchable: true, Exported: true},
	{Name: "name_4", Label: "Stock Snapshot name 4", Kind: "string", Searchable: true, Exported: true},
	{Name: "status_4", Label: "Stock Snapshot status 4", Kind: "string", Searchable: true, Exported: true},
	{Name: "priority_4", Label: "Stock Snapshot priority 4", Kind: "string", Searchable: true, Exported: true},
	{Name: "amount_4", Label: "Stock Snapshot amount 4", Kind: "string", Searchable: true, Exported: true},
	{Name: "active_4", Label: "Stock Snapshot active 4", Kind: "string", Searchable: true, Exported: true},
	{Name: "version_4", Label: "Stock Snapshot version 4", Kind: "string", Searchable: true, Exported: true},
	{Name: "created_at_4", Label: "Stock Snapshot created at 4", Kind: "string", Searchable: true, Exported: true},
	{Name: "updated_at_4", Label: "Stock Snapshot updated at 4", Kind: "string", Searchable: true, Exported: true},
	{Name: "owner_4", Label: "Stock Snapshot owner 4", Kind: "string", Searchable: true, Exported: true},
	{Name: "region_4", Label: "Stock Snapshot region 4", Kind: "string", Searchable: true, Exported: true},
	{Name: "source_4", Label: "Stock Snapshot source 4", Kind: "string", Searchable: true, Exported: true},
	{Name: "category_4", Label: "Stock Snapshot category 4", Kind: "string", Searchable: true, Exported: true},
	{Name: "group_4", Label: "Stock Snapshot group 4", Kind: "string", Searchable: true, Exported: true},
	{Name: "channel_4", Label: "Stock Snapshot channel 4", Kind: "string", Searchable: true, Exported: true},
	{Name: "note_4", Label: "Stock Snapshot note 4", Kind: "string", Searchable: true, Exported: true},
	{Name: "external_id_4", Label: "Stock Snapshot external id 4", Kind: "string", Searchable: true, Exported: true},
	{Name: "tenant_4", Label: "Stock Snapshot tenant 4", Kind: "string", Searchable: true, Exported: true},
	{Name: "checksum_4", Label: "Stock Snapshot checksum 4", Kind: "string", Searchable: true, Exported: true},
	{Name: "revision_4", Label: "Stock Snapshot revision 4", Kind: "string", Searchable: true, Exported: true},
}

func FieldByName(name string) (FieldDescriptor, bool) {
	for _, field := range StandardFields {
		if field.Name == name {
			return field, true
		}
	}
	return FieldDescriptor{}, false
}

func ExportedFieldNames() []string {
	result := make([]string, 0)
	for _, field := range StandardFields {
		if field.Exported {
			result = append(result, field.Name)
		}
	}
	return result
}

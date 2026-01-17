package plugin

func (ap *ActivePlugin) ToDTO() PluginDTO {
	return PluginDTO{
		Metadata: ap.Metadata,
		Routes:   ap.Routes,
		Schemas:  ap.Schemas,
	}
}

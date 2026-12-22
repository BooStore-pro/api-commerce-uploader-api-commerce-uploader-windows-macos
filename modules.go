package main

type Field struct {
	Name string
	Type string // string, int, bool, list, json
}

type ModuleDef struct {
	Key          string
	Icon         string
	APIPath      string
	Subdir       string
	EnvelopeKey  string
	ContentField string
	IsCSS        bool
	Fields       []Field
}

var Modules = []ModuleDef{
	{
		Key: "articles", Icon: "📝", APIPath: "blog/articles", Subdir: "blog", EnvelopeKey: "articles", ContentField: "description",
		Fields: []Field{
			{"id", "int"}, {"title", "string"}, {"slug", "string"}, {"language", "string"}, {"category_id", "int"},
			{"status", "int"}, {"datestamp", "string"}, {"meta_title", "string"}, {"meta_description", "string"},
			{"meta_keywords", "string"}, {"tags", "json"}, {"short_description", "string"}, {"image", "string"},
			{"images", "json"}, {"delete", "bool"},
		},
	},
	{
		Key: "blog_categories", Icon: "📰", APIPath: "blog/categories", Subdir: "blog_categories", EnvelopeKey: "categories", ContentField: "category_text",
		Fields: taxonomyFields("category", true),
	},
	{
		Key: "pages", Icon: "📄", APIPath: "pages", Subdir: "pages", EnvelopeKey: "pages", ContentField: "description",
		Fields: []Field{
			{"id", "int"}, {"title", "string"}, {"slug", "string"}, {"language", "string"}, {"short_description", "string"},
			{"meta_title", "string"}, {"meta_description", "string"}, {"meta_keywords", "string"}, {"status", "int"},
			{"show", "int"}, {"show_tree", "int"}, {"show_inlist", "int"}, {"schema", "int"}, {"priority", "int"},
			{"datestamp", "string"}, {"multilangid", "string"}, {"author", "string"}, {"image", "string"},
			{"meta_html", "string"}, {"cat_tree", "json"}, {"delete", "bool"},
		},
	},
	{
		Key: "blocks", Icon: "🧩", APIPath: "blocks", Subdir: "blocks", EnvelopeKey: "blocks", ContentField: "description",
		Fields: []Field{
			{"id", "int"}, {"name", "string"}, {"title", "string"}, {"language", "string"}, {"position", "string"},
			{"menu_order", "int"}, {"show", "int"}, {"show_on_page", "json"}, {"show_on_device", "string"},
			{"access", "string"}, {"querystring_show", "string"}, {"querystring_hide", "string"},
			{"script", "string"}, {"script_async", "int"}, {"div", "string"}, {"delete", "bool"},
		},
	},
	{
		Key: "products", Icon: "📦", APIPath: "products", Subdir: "products", EnvelopeKey: "products", ContentField: "description",
		Fields: []Field{
			{"id", "int"}, {"title", "string"}, {"slug", "string"}, {"language", "string"}, {"sku", "string"},
			{"price", "string"}, {"regular_price", "string"}, {"stock_status", "string"}, {"stock_quantity", "string"},
			{"categories", "json"}, {"producer", "json"}, {"images", "json"}, {"attributes", "json"},
			{"variations", "json"}, {"dimensions", "string"}, {"weight", "string"}, {"short_description", "string"},
			{"description_tab_1", "string"}, {"description_tab_2", "string"}, {"description_tab_3", "string"},
			{"description_tab_4", "string"}, {"meta_title", "string"}, {"meta_description", "string"},
			{"meta_keywords", "string"}, {"status", "int"}, {"featured", "int"}, {"new", "int"},
			{"promotion", "int"}, {"currency", "string"}, {"delete", "bool"},
		},
	},
	{
		Key: "shop_categories", Icon: "📂", APIPath: "products/categories", Subdir: "shop_categories", EnvelopeKey: "categories", ContentField: "category_text",
		Fields: taxonomyFields("category", false),
	},
	{
		Key: "shop_producers", Icon: "🏭", APIPath: "products/producers", Subdir: "shop_producers", EnvelopeKey: "producers", ContentField: "producer_text",
		Fields: taxonomyFields("producer", false),
	},
	{
		Key: "shop_collections", Icon: "📚", APIPath: "products/collections", Subdir: "shop_collections", EnvelopeKey: "collections", ContentField: "collection_text",
		Fields: taxonomyFields("collection", false),
	},
	{
		Key: "comments", Icon: "💬", APIPath: "comments", Subdir: "comments", EnvelopeKey: "comments", ContentField: "text",
		Fields: []Field{
			{"id", "int"}, {"type", "string"}, {"page_type", "string"}, {"page_id", "int"}, {"parent_id", "int"},
			{"author_name", "string"}, {"author_email", "string"}, {"rating", "int"}, {"text_good", "string"},
			{"text_bad", "string"}, {"hide", "int"}, {"delete", "bool"},
		},
	},
	{
		Key: "styles", Icon: "🎨", APIPath: "styles", Subdir: "", IsCSS: true,
	},
}

func taxonomyFields(prefix string, withMultilang bool) []Field {
	fields := []Field{
		{"id", "int"},
		{prefix + "_name", "string"},
		{prefix + "_title", "string"},
		{prefix + "_title_inpage", "string"},
		{prefix + "_parent_id", "int"},
		{prefix + "_lang", "string"},
		{prefix + "_visible", "int"},
		{prefix + "_access", "int"},
		{prefix + "_show_tree", "int"},
		{prefix + "_position", "int"},
		{prefix + "_button", "string"},
		{prefix + "_meta_d", "string"},
		{prefix + "_meta_k", "string"},
		{prefix + "_text_position", "int"},
		{prefix + "_image", "string"},
		{prefix + "_image_settings", "int"},
		{"resize_width", "int"},
		{prefix + "_settings_comments", "string"},
		{prefix + "_settings_tags", "int"},
		{prefix + "_settings_rating", "int"},
		{prefix + "_password", "string"},
		{prefix + "_allow_submit_page", "int"},
		{prefix + "_inside_text_style", "int"},
		{prefix + "_onpage", "int"},
		{prefix + "_seemore_blog", "string"},
		{prefix + "_order_by", "string"},
		{prefix + "_sort_by", "string"},
		{prefix + "_datestamp", "string"},
		{"delete", "bool"},
	}
	if withMultilang {
		fields = append(fields, Field{prefix + "_multilangid", "string"})
	}
	return fields
}

func moduleByKey(key string) *ModuleDef {
	for i := range Modules {
		if Modules[i].Key == key {
			return &Modules[i]
		}
	}
	return nil
}

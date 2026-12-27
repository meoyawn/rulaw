// Package seed lists the acts a new knowledge base starts with.
package seed

// Document is one act on the official portal.
type Document struct {
	Code string // short name used in commands and citations
	Name string
	Hash string // portal identifier, stable across redactions
}

// Documents lists the codes published at http://pravo.gov.ru/codex/ in display
// order. Later changes go through "rulaw-build add" and "remove".
var Documents = []Document{
	{"ГК-1", "Гражданский кодекс, часть первая", "ba747b7c430fdfb9405741d818463a26af1577a680f7a9ab6318cc6f4faa1121"},
	{"ГК-2", "Гражданский кодекс, часть вторая", "c5515b06c932bdfbd67b34f5b856bb8317deaabded3eacae2ebadfd4c6703785"},
	{"ГК-3", "Гражданский кодекс, часть третья", "4420d99c9eb3a210be9c946b1668b59acfb944f1129f0beaf1bd82d03449122c"},
	{"ГК-4", "Гражданский кодекс, часть четвёртая", "3edc1b4f0e70ca1c9191422c7c01743f4316210d72f59b4a45581dd70060fb13"},
	{"НК-1", "Налоговый кодекс, часть первая", "b113c2e08341853ef53a8dad4585b513d96f85e0f3d0d246a25ecf52e40608db"},
	{"НК-2", "Налоговый кодекс, часть вторая", "6d30a92f830312a1b62d0a002c635c3e667c52e1059a82525dd65cb8e2bbe0a6"},
	{"ТК", "Трудовой кодекс", "03bdee8f44a71247d7ba3342484326dbc3fa292d3caae9f88ada4b1ee38c20d9"},
	{"КоАП", "Кодекс об административных правонарушениях", "6639c6c6580e8aa0bdf84170d25823669dfb6a4144b03da245ef4889f24765c0"},
	{"КАС", "Кодекс административного судопроизводства", "301b8e7807e422d78de841e939939cb07d46851f945e2039d13fa8b38623557f"},
	{"ГрК", "Градостроительный кодекс", "fc01bd4ee09272d641c80b86f8be9f750ca1137e1402dd267b5b991e64ad45b1"},
	{"ГПК", "Гражданский процессуальный кодекс", "34099dcc0eb7647de8e2af5a8ff35414410745ba6b4f742a81842946c1a6670e"},
	{"АПК", "Арбитражный процессуальный кодекс", "2464a0020ca4de3955dedd4369ba3d1bbbc846a28422a1b7c06ff6098086e8c3"},
	{"УК", "Уголовный кодекс", "f29a592d348b400651a6760273edea9dfcbb75f4d56777c1c5b99233244b404c"},
	{"УПК", "Уголовно-процессуальный кодекс", "fe66afca01e13d9cd5c9372505774708c90daa44c9410084df9c1b64e0635a03"},
	{"УИК", "Уголовно-исполнительный кодекс", "7f2d72fdcce53161ff2e24ed5f79b59257bb81285e5e7a77c33b32bc88d32848"},
	{"ЗК", "Земельный кодекс", "f7e8a05ab96295ade2be3c550c15fdb66646f0b16f0f65c5aad57b59577acb74"},
	{"ЖК", "Жилищный кодекс", "8b4a1920bd1b392ecc9684dc74ddebb02da5af465df06bc4a7ff8c2baf3915ce"},
	{"СК", "Семейный кодекс", "67c8f9935a6c27bd4075a7e8c1965e7acabbdf019e8dcf764d9203a17ddfcf67"},
	{"ВК", "Водный кодекс", "22ab398631ebf15f4c8e7cfbc229e36cd2c98f61dd095934c64eb2106d370190"},
	{"ЛК", "Лесной кодекс", "d7e701370b68103b6266adeef0600c62b8fdd7c8517eb57fcfdf22995ab90958"},
	{"ВзК", "Воздушный кодекс", "24690944a51bce854e2e6669730e80e6290a77c2c2b574149c999989143e3a0c"},
	{"БК", "Бюджетный кодекс", "1e6024ba3941a2db83058b219a73643f87ad32f9f6bb5c9fd9b4bcb5aaa3f979"},
	{"КВВТ", "Кодекс внутреннего водного транспорта", "1e0511819057ac27ce824e6862488cd24ce5a98760c6aa2116112515fd7fd3d0"},
	{"КТМ", "Кодекс торгового мореплавания", "779dc3826f8590b9834ef488b94ccf833f26cde0f112edc741f9becd629adf96"},
}

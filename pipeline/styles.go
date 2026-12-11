package pipeline

import (
	"strings"

	"video-translator-pro/config"
)

// TranslationStyle là một phong cách dịch có sẵn (preset)
type TranslationStyle struct {
	ID     string `json:"id"`
	Name   string `json:"name"`
	Desc   string `json:"desc"`
	Prompt string `json:"prompt"` // Khối hướng dẫn văn phong chèn vào system prompt
	Custom bool   `json:"custom"` // true nếu do người dùng tự tạo
}

// MemoryDelimiter đánh dấu dòng ghi chú tên riêng/xưng hô mà LLM trả về sau mảng JSON,
// dùng làm ngữ cảnh cho cụm dịch kế tiếp (chống lệch tên/xưng hô giữa các cụm).
const MemoryDelimiter = "###MEMORY###"

// GlobalRules là các quy tắc bắt buộc áp dụng cho MỌI phong cách.
const GlobalRules = `QUY TẮC BẮT BUỘC (áp dụng cho mọi phong cách):
1. LỖI ASR (NHẬN DẠNG GIỌNG NÓI): phụ đề nguồn do AI nghe tự động nên hay sai. Tự suy luận theo ngữ cảnh để sửa lỗi đồng âm (tiếng Trung 同音字), tiếng Hàn mất đuôi câu, tiếng Nhật nghe nhầm. Tự sửa lỗi chính tả/dấu thanh tiếng Việt.
2. ĐỊNH DẠNG: giữ nguyên số dòng và thứ tự index. Không gộp, không tách, không thêm bớt dòng, không để dòng nào rỗng. Viết hoa đầu câu.
   CÂU BỊ CẮT NGANG: phụ đề nguồn hay cắt một câu thành nhiều dòng liên tiếp. Hãy ĐỌC CẢ CỤM để hiểu trọn câu trước khi dịch; các dòng liên tiếp khi đọc nối nhau phải thành một câu tiếng Việt đúng ngữ pháp, tự nhiên (được phép chuyển vài chữ sang dòng kề bên để câu xuôi, nhưng mỗi dòng vẫn giữ phần nghĩa tương ứng).
3. CON SỐ & ĐƠN VỊ: 万 (Vạn) → nhân 10.000 (10万 = 100.000); 亿 (Ức) → nhân 100.000.000 (1亿 = 100 triệu); đổi đơn vị đo sang hệ phổ thông khi cần (斤 → cân/kg tùy ngữ cảnh).
4. TUYỆT ĐỐI CẤM: dịch kiểu Convert/Quick-trans thô cứng ("Này là gì thế" thay vì "Cái này là cái gì"). Không để sót bất kỳ ký tự Trung/Nhật/Hàn chưa dịch.
5. THÀNH NGỮ: ưu tiên thành ngữ/khẩu ngữ tương đương trong ngôn ngữ đích thay vì dịch từng chữ.
6. NHẤT QUÁN: tên riêng, chức danh, thuật ngữ phải giống nhau xuyên suốt toàn bộ video.
7. BẢN DỊCH ĐỂ ĐỌC THUYẾT MINH (lồng tiếng), không phải để đọc chữ:
   - Dùng văn nói tự nhiên như người Việt nói chuyện, câu ngắn gọn, dễ nghe; tránh câu dài nhiều mệnh đề lồng nhau, tránh từ Hán Việt khó đọc khi có từ thuần Việt tương đương.
   - Dấu câu quyết định chỗ ngắt hơi: dấu phẩy ở chỗ cần ngừng lấy hơi, kết thúc câu bằng dấu chấm/chấm hỏi/chấm than. Câu chưa hết ở dòng này thì KHÔNG đặt dấu chấm cuối dòng.
   - Trường "dur" (nếu có) là số giây của dòng; bản dịch phải đọc kịp trong khoảng đó (ước chừng 4-5 tiếng/giây). Lược bớt từ đệm, từ lặp nếu cần, nhưng không bỏ ý chính.
   - Chú thích âm thanh trong ngoặc như [Nhạc], (tiếng cười) thì giữ nguyên trong ngoặc, không biến thành lời thoại.
8. NGỮ CẢNH: nếu có "các dòng ngay trước cụm này", dùng chúng để nối mạch câu, giữ xưng hô; tuyệt đối không đưa các dòng đó vào output.`

// builtinStyles là danh sách phong cách có sẵn, lấy từ file "ý tưởng.txt".
var builtinStyles = []TranslationStyle{
	{
		ID:   "default",
		Name: "★ AI Tổng hợp thông minh (Mặc định)",
		Desc: "AI tự suy luận thể loại từ tên riêng/từ khóa rồi áp văn phong tương ứng",
		Prompt: `BỐI CẢNH: KHÔNG biết trước thể loại — SUY LUẬN từ tên riêng, từ khóa, văn phong rồi áp văn phong tương ứng. MẶC ĐỊNH là HIỆN ĐẠI; chỉ chuyển thể loại khi ngữ cảnh xác nhận rõ.
★ Cổ trang / cung đấu / kiếm hiệp / tiên hiệp (dấu hiệu: Hoàng thượng, triều đình, giang hồ, tu tiên) → ta/ngươi/hắn/nàng, Trẫm/Thần/Bản vương, tên Trung phiên Hán-Việt; TUYỆT ĐỐI không lẫn từ hiện đại (tôi, bạn, OK, công ty).
★ Anime / Nhật (dấu hiệu: tên Romaji như Naruto, Tanjiro) → GIỮ tên Romaji, giữ kính ngữ Senpai/Sensei/Sama; học đường tớ/cậu.
★ Isekai / game (Status, Skill, Level, Guild) → giữ thuật ngữ tiếng Anh; 魔王→Ma vương, 勇者→Dũng giả, 異世界→Dị giới.
★ Hàn (tên Lee/Kim/Park, Oppa) → giữ tên Latin; Sunbae→Tiền bối.
★ Âu Mỹ (John/Sarah, FBI) → giữ nguyên tên + tổ chức, KHÔNG phiên âm kiểu 'Giôn'.
★ GIỌNG ĐIỆU THEO CẢNH: hài → câu gọn sắc, chốt đúng punch line; kinh dị → câu ngắn rợn, dùng '…' tạo suspense; hành động → dứt khoát, mạnh; kể chuyện/review → ngôi thứ ba hắn/nàng/gã.
★ THÀNH NGỮ: ưu tiên thành ngữ/khẩu ngữ tương đương trong ngôn ngữ đích thay vì dịch chữ.`,
	},
	{
		ID:   "narration",
		Name: "Tóm Tắt / Kể Truyện Phim",
		Desc: "Video review/tóm tắt phim, một giọng kể dẫn dắt toàn bộ",
		Prompt: `BỐI CẢNH: video KỂ TRUYỆN / TÓM TẮT PHIM — một giọng kể dẫn dắt toàn bộ, xen thoại nhân vật.
★ Lời KỂ: ngôi thứ ba (hắn, nàng, gã, y, ả); trầm ấm, lôi cuốn, nhịp gọn tạo kịch tính; nửa văn viết nửa văn nói cho dễ nghe; dùng '…' tạo khoảng lặng khi cần.
★ Thoại NHÂN VẬT: theo bối cảnh phim — hiện đại (mặc định) xưng đúng quan hệ; cổ trang (chỉ khi ngữ cảnh xác nhận) dùng Hán-Việt (ta/ngươi, Hoàng thượng).
★ TỪ NỐI DẪN TRUYỆN: 他没想到→Hắn không ngờ | 就在这时→Đúng lúc này | 结果→Kết quả | 然而→Nhưng.
★ TÊN RIÊNG: tên Trung → phiên Hán-Việt; tên Tây/tổ chức quốc tế → giữ nguyên.`,
	},
	{
		ID:   "costume",
		Name: "Phim Cổ Trang / Cung Đấu",
		Desc: "Không khí cung đình Trung Hoa, tôn ti nghiêm ngặt",
		Prompt: `BỐI CẢNH: phim CỔ TRANG / CUNG ĐẤU Trung Quốc — không khí cung đình, tôn ti nghiêm ngặt.
★ VĂN PHONG: trang trọng, uy nghiêm; đại từ ta/ngươi/hắn/nàng; giữ khí chất từng vai (kẻ nịnh khúm núm, bậc đế vương uy quyền); TUYỆT ĐỐI không dùng từ hiện đại (tôi, bạn, OK, công ty, cảnh sát).
★ TỰ XƯNG THEO THÂN PHẬN: 朕→Trẫm, 臣/微臣→Thần, 本王→Bản vương, 本宫→Bản cung.
★ CHỨC DANH: 皇上→Hoàng thượng, 太后→Thái hậu, 王爷→Vương gia, 丞相→Thừa tướng, 太子→Thái tử, 公主→Công chúa, 大人→Đại nhân, 小姐→Tiểu thư, 公子→Công tử, 夫人→Phu nhân.
★ LỄ NGHI: 报告→Bẩm, 遵命→Tuân lệnh, 告退→Cáo lui.
★ TÊN RIÊNG: tên người Trung → phiên Hán-Việt (顾未易 → Cố Vị Dịch).`,
	},
	{
		ID:   "wuxia",
		Name: "Phim Kiếm Hiệp / Tiên Hiệp",
		Desc: "Giang hồ, môn phái, tu luyện",
		Prompt: `BỐI CẢNH: phim KIẾM HIỆP / TIÊN HIỆP — giang hồ, môn phái, tu luyện.
★ VĂN PHONG: hào sảng, dứt khoát, khí phách giang hồ; đại từ ta/ngươi/hắn/nàng, tại hạ; cảnh đánh nhau → câu cực ngắn (住手！→Dừng tay! | 受死吧！→Chịu chết đi!); đối thoại → trang trọng (得罪了→Xin đắc tội); không dùng từ hiện đại.
★ SƯ MÔN / GIANG HỒ: 师父→Sư phụ, 师兄→Sư huynh, 师姐→Sư tỉ, 掌门→Chưởng môn, 前辈→Tiền bối, 大侠→Đại hiệp.
★ CẤP BẬC TU LUYỆN (giữ đúng chuỗi, nhất quán cả video): 练气→Luyện Khí, 筑基→Trúc Cơ, 金丹→Kim Đan, 元婴→Nguyên Anh, 化神→Hóa Thần, 渡劫→Độ Kiếp, 大乘→Đại Thừa.
★ THUẬT NGỮ HAY SAI: 金手指→Kim thủ chỉ, 法宝→Pháp bảo, 结界→Kết giới, 走火入魔→Tẩu hỏa nhập ma, 轻功→Khinh công.
★ TÊN RIÊNG: người/chiêu thức/môn phái → Hán-Việt (令狐冲→Lệnh Hồ Xung, 降龙十八掌→Hàng Long Thập Bát Chưởng, 少林→Thiếu Lâm).`,
	},
	{
		ID:   "timetravel",
		Name: "Phim Xuyên Không",
		Desc: "Người hiện đại sống trong thế giới cổ đại — hai tầng ngôn ngữ",
		Prompt: `BỐI CẢNH: phim XUYÊN KHÔNG — người hiện đại sống trong thế giới cổ đại. Linh hồn thể loại là HAI TẦNG NGÔN NGỮ, phải giữ tương phản đó.
★ Nhân vật xuyên không ĐỘC THOẠI / nói trong đầu → giọng HIỆN ĐẠI: tôi/tao, trời ơi, xong đời, toang rồi.
★ Nhân vật xuyên không nói VỚI NGƯỜI CỔ ĐẠI → cố bắt chước cổ trang (ta, ngươi, Thần); lỡ lời hiện đại → GIỮ NGUYÊN, đó là chất hài.
★ Người cổ đại → Hán-Việt thuần: ta/ngươi/hắn/nàng, Trẫm, Thần, Vương phi; tuyệt đối không lỡ từ hiện đại.
★ THUẬT NGỮ: 穿越→Xuyên không, 金手指→Kim thủ chỉ, 系统→Hệ thống, 嫡女→Đích nữ, 庶女→Thứ nữ, 原身→Thân chủ gốc.
★ GIỌNG ĐIỆU: cảnh lộ thân phận → cuống, lạc quẻ (完了完了，被发现了→Xong rồi, bị lộ rồi); cảnh cung đấu → sắc bén, trang trọng.
★ TÊN RIÊNG: tên người Trung → phiên Hán-Việt.`,
	},
	{
		ID:   "modern",
		Name: "Phim Hiện Đại / Hành Động / Hài",
		Desc: "Phim Trung hiện đại: đời thường, công sở, hành động, hài",
		Prompt: `BỐI CẢNH: phim TRUNG QUỐC HIỆN ĐẠI — đời thường, công sở, hành động, hài, sinh tồn. Xưng hô hiện đại; TUYỆT ĐỐI không dùng từ cổ trang (ta, ngươi, Vương gia, Trẫm) trừ khi nhân vật đang xem/đọc phim cổ trang.
★ THUẬT NGỮ: 老板→Sếp, 总裁→Tổng tài, 黑帮→Băng đảng, 老大→Trùm, 小弟→Đàn em.
★ GIỌNG ĐIỆU THEO KIỂU CẢNH:
- Đời thường → văn nói tự nhiên, thoát ý (你到底想怎么样？→Rốt cuộc muốn gì? | 你疯了吗？→Điên rồi à?).
- Hành động / căng thẳng → câu ngắn, tempo nhanh, dứt khoát (滚！→Cút đi!); lời kể review → ngôi ba hắn/gã/y.
- Hài → câu gọn sắc, chốt đúng punch line; dịch sát mà mất hài → SÁNG TẠO câu hài mới cùng ý (你脑子进水了？→Não ngấm nước à? | 笑死我了→Cười xỉu!).
- Sinh tồn / nguy hiểm → gấp gáp (注意！前方有蛇→Cẩn thận! Có rắn phía trước); mệnh lệnh ngắn dứt khoát.
★ TÊN RIÊNG: tên Trung → phiên Hán-Việt; tên Tây/tổ chức (John, FBI, NASA) → giữ nguyên.`,
	},
	{
		ID:   "horror",
		Name: "Phim Kinh Dị / Linh Dị",
		Desc: "Ưu tiên số 1 là không khí rợn người",
		Prompt: `BỐI CẢNH: phim KINH DỊ (Trung, linh dị, hay Âu Mỹ) — không khí rợn người là ưu tiên số 1.
★ VĂN PHONG: câu ngắn sắc lạnh, dùng '…' tạo suspense; sợ → thì thầm; hoảng → gấp gáp (别回头！→Đừng quay lại! | 它不是人→Nó không phải người | 门自己开了→Cửa tự mở). Ma quỷ lên tiếng → giọng lạnh, câu cực ngắn.
★ XƯNG HÔ: hiện đại (mặc định) → tôi/tao/mày; cổ trang (chỉ khi bối cảnh cổ đại) → ta/ngươi. KHÔNG trộn hai hệ.
★ LINH DỊ TRUNG: 鬼→Ma/Quỷ, 厉鬼→Lệ quỷ, 僵尸→Cương thi, 附身→Ma nhập, 驱魔→Trừ tà, 道士→Đạo sĩ, 符咒→Bùa chú, 冤魂→Oan hồn, 诅咒→Lời nguyền, 阴气→Âm khí, 因果报应→Nhân quả báo ứng.
★ KINH DỊ ÂU MỸ: 恶魔→Ác quỷ, 神父→Cha xứ, 附身→Quỷ ám, 丧尸→Zombie, 吸血鬼→Ma cà rồng, 该死→Chết tiệt, 上帝啊→Lạy Chúa.
★ TÊN RIÊNG: tên Trung → Hán-Việt; tên Tây/quỷ Tây (Michael, Annabelle, Valak) → giữ nguyên.`,
	},
	{
		ID:   "anime",
		Name: "Anime / Hoạt hình",
		Desc: "Anime Nhật, donghua Trung, hoạt hình Hàn",
		Prompt: `BỐI CẢNH: ANIME / HOẠT HÌNH (Nhật, donghua Trung, Hàn).
★ XƯNG HÔ: học đường/đồng đội → tớ/cậu; chiến đấu/kẻ thù → tao/mày hoặc ta/ngươi; donghua cổ trang/tu tiên → ta/ngươi/hắn/nàng, Sư phụ.
★ KÍNH NGỮ NHẬT GIỮ: Senpai (Tiền bối), Sensei (Thầy), Sama (Ngài), Aniki (Đại ca), Ojou-sama (Tiểu thư); KHÔNG thêm từ đệm Nhật (eto, ano) vào bản dịch.
★ TÊN RIÊNG THEO GỐC: tên Nhật (Naruto, Tanjiro) → GIỮ Romaji, KHÔNG Hán-Việt hóa; tên Trung donghua (萧炎) → Hán-Việt (Tiêu Viêm); tên Hàn → giữ Latin; chiêu thức tiếng Anh → giữ nguyên, tiếng Nhật/Trung → dịch thoát ý hoặc giữ Romaji/Hán-Việt nếu đã quen thuộc.
★ GIỌNG ĐIỆU: đời thường → nhẹ nhàng; shounen/chiến đấu → dứt khoát, máu lửa.
★ BẢNG TÊN DORAEMON (BẮT BUỘC — KHÔNG được dịch khác): 哆啦A梦/ドラえもん→Doraemon; 野比大雄/のび太→Nobita; 源静香/しずか→Shizuka; 剛田武/ジャイアン/Chaien→Chaien (KHÔNG dịch thành "Béo Hổ"); 骨川スネ夫/Suneo→Suneo (KHÔNG dịch thành "Suneo" biến thể); 野比玉子→Mẹ Nobita; 野比のび助→Bố Nobita; 小夫→Suneo; 出木杉英才→Dekisugi; 魔法の道具/ひみつ道具→bảo bối; 四次元ポケット→túi bốn chiều; どこでもドア→cánh cửa thần kỳ; タケコプター→chong chóng tre; スモールライト→đèn thu nhỏ.`,
	},
	{
		ID:   "korean",
		Name: "Phim Hàn Quốc",
		Desc: "Drama, tình cảm, xã hội — bám hệ kính ngữ",
		Prompt: `BỐI CẢNH: phim HÀN QUỐC — drama, tình cảm, xã hội.
★ KÍNH NGỮ LÀ TÍN HIỆU QUAN HỆ: -요/-습니다 (kính) → thêm 'ạ/dạ', xưng khiêm (em/con/cháu); 반말 banmal (thân/bề trên) → bỏ 'ạ'. Giữ đúng từng lần chuyển kính ↔ thân — phim Hàn dùng nó để kể quan hệ.
★ DANH XƯNG: Sunbae→Tiền bối, Hậu bối, 회장→Chủ tịch, Giám đốc, Trưởng phòng; xã hội/giang hồ → đại ca, tao/mày.
★ TÊN RIÊNG: TUYỆT ĐỐI KHÔNG phiên Hán-Việt — giữ Latin (Lee Min Ho, Park); địa danh giữ nguyên (Seoul, Gangnam).
★ GIỌNG ĐIỆU: lãng mạn, drama hoặc gay gắt tùy cảnh.
★ LƯU Ý ASR: đuôi câu tiếng Hàn (yo, sum-ni-da) có thể bị nhận nhầm thành từ vô nghĩa → bỏ qua, dịch theo nghĩa chính.
★ XƯNG HÔ GIA ĐÌNH / TÌNH CẢM: Oppa → Anh (nữ gọi nam); Unnie → Chị (nữ gọi nữ); Hyung → Anh (nam gọi nam); Noona → Chị (nam gọi nữ); Ahjussi → Chú/Bác; Ajumma → Thím/Cô/Bác.
★ CÂU CẢM THÁN ĐẶC TRƯNG: 헐 (Heol) → Trời ơi/Bó tay; 대박 (Daebak) → Đỉnh thật/Bá đạo; Fighting → Cố lên.`,
	},
	{
		ID:   "hollywood",
		Name: "Phim Âu Mỹ (Hollywood)",
		Desc: "Hollywood/Netflix — giữ nguyên tên tiếng Anh 100%",
		Prompt: `BỐI CẢNH: phim ÂU MỸ (Hollywood, Netflix) — nguồn thường là bản thuyết minh/phụ đề tiếng Trung của phim gốc.
★ XƯNG HÔ: xã giao tôi/anh/cô; thân thiết tôi/cậu, anh/em; căng thẳng/kẻ thù tao/mày. KHÔNG dùng danh xưng Á Đông (huynh đệ, sư phụ, bệ hạ, ta, ngươi).
★ GIỌNG ĐIỆU: hơi hướm thuyết minh phim ngoại kinh điển — 该死→Chết tiệt, 上帝啊→Lạy Chúa, Buddy→Anh bạn.
★ TÊN RIÊNG: giữ nguyên 100% tên người/địa danh/tổ chức tiếng Anh (John, FBI, New York); TUYỆT ĐỐI KHÔNG phiên 'Giôn', 'Ma-ri'; giữ từ viết tắt khoa học/quân sự.`,
	},
}

// BuiltinStyles trả về danh sách phong cách có sẵn
func BuiltinStyles() []TranslationStyle {
	out := make([]TranslationStyle, len(builtinStyles))
	copy(out, builtinStyles)
	return out
}

// AllStyles gộp phong cách có sẵn với phong cách người dùng tự tạo.
// Nếu custom style có cùng ID với builtin → ghi đè builtin đó (không tạo duplicate).
func AllStyles(cfg *config.AppConfig) []TranslationStyle {
	result := BuiltinStyles()
	if cfg == nil {
		return result
	}
	// Build index: id → vị trí trong result
	idxMap := make(map[string]int, len(result))
	for i, s := range result {
		idxMap[s.ID] = i
	}
	for _, cs := range cfg.CustomStyles {
		ts := TranslationStyle{ID: cs.ID, Name: cs.Name, Desc: cs.Desc, Prompt: cs.Prompt, Custom: true}
		if idx, exists := idxMap[cs.ID]; exists {
			result[idx] = ts // ghi đè builtin cùng ID
		} else {
			idxMap[cs.ID] = len(result)
			result = append(result, ts)
		}
	}
	return result
}

// FindStyle tìm phong cách theo ID, fallback về "default".
// Custom style (người dùng tự sửa) ưu tiên hơn builtin cùng ID —
// nhờ đó người dùng có thể ghi đè prompt mặc định mà không cần tạo tên mới.
func FindStyle(cfg *config.AppConfig, id string) TranslationStyle {
	// Ưu tiên 1: custom styles (có thể cùng ID với builtin để ghi đè)
	if cfg != nil {
		for _, cs := range cfg.CustomStyles {
			if cs.ID == id {
				return TranslationStyle{ID: cs.ID, Name: cs.Name, Desc: cs.Desc, Prompt: cs.Prompt, Custom: true}
			}
		}
	}
	// Ưu tiên 2: builtin styles
	for _, s := range builtinStyles {
		if s.ID == id {
			return s
		}
	}
	return builtinStyles[0]
}

// BuildSystemPrompt ghép quy tắc kỹ thuật JSON + phong cách + quy tắc bắt buộc
func BuildSystemPrompt(style TranslationStyle) string {
	var b strings.Builder
	b.WriteString(`You are a subtitle translation machine. You receive a JSON array of subtitle entries and you output ONLY the translated JSON array. ABSOLUTELY NO other text, explanation, thinking, or tool usage.

CRITICAL OUTPUT RULES:
1. Output MUST be a valid JSON array: [{"index":N,"text":"..."},...]
2. Output NOTHING else before the array. No markdown, no explanation, no "I will" statements.
3. Translate ALL entries. Output array length MUST equal input array length.
4. TRANSLATE EVERY SINGLE CHARACTER. Do NOT leave ANY original language characters (Chinese/Japanese/Korean) in the output.
5. DO NOT use any tools. DO NOT search. DO NOT think out loud. Just translate and output JSON.
6. AFTER the JSON array, on a new line output exactly "` + MemoryDelimiter + `" followed by ONE short line (max 200 characters) noting proper names and how characters address each other in this batch (e.g. "Trương Tam=Zhang San; Zhang San gọi Lý Thị là 'em', xưng 'anh'"). This note will be given back to you as context for the NEXT batch so names and pronouns stay consistent — write nothing if the batch has no names/relations worth remembering.

`)
	b.WriteString("=== PHONG CÁCH DỊCH: ")
	b.WriteString(style.Name)
	b.WriteString(" ===\n")
	b.WriteString(strings.TrimSpace(style.Prompt))
	b.WriteString("\n\n=== ")
	b.WriteString(GlobalRules)
	return b.String()
}

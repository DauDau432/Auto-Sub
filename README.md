# Video Translator Pro

App Windows lồng tiếng (thuyết minh) video sang ngôn ngữ khác. Bạn đưa vào một video hoặc link YouTube; app nhận diện lời nói, dịch, đọc lại bằng giọng AI rồi ghép vào video gốc.

- **Nhận diện giọng nói** bằng Whisper. Máy có card NVIDIA thì tự chạy bằng GPU.
- **Dịch ngay trên máy**, miễn phí và không cần API, bằng llama.cpp + Qwen3.5. Vẫn có thể dịch qua API kiểu OpenAI (ChatGPT, Grok, LM Studio...).
- **Giọng đọc tự nhiên** bằng Edge-TTS: gom câu, ngắt nghỉ đúng chỗ. Câu dài hơn khoảng trống trong video thì được rút gọn rồi đọc lại.
- **Phụ đề là tùy chọn**, mặc định tắt. Có thể gắn phụ đề mềm (bật/tắt được trong trình phát) hoặc đốt cứng vào hình.
- **Tài nguyên tải theo nhu cầu**: Whisper, FFmpeg và model không nằm trong repo. App tự tải khi cần, và tải tiếp được nếu mạng chập chờn.

---

## Dành cho người dùng

### 1. Máy cần có gì

| Thành phần | Bắt buộc? | Ghi chú |
|---|---|---|
| Windows 10/11 64-bit | Có | |
| WebView2 Runtime | Có | Win 11 có sẵn; Win 10 thiếu thì app tự gợi ý cài |
| Python 3.8+ | Có | Tải tại [python.org](https://www.python.org/downloads/), **nhớ tích "Add Python to PATH"** |
| `edge-tts` | Có | `pip install edge-tts` (giọng đọc cần Internet) |
| `yt-dlp` + Node.js hoặc Deno | Chỉ khi dùng link YouTube | `pip install -U "yt-dlp[default]"`, rồi cài [Node.js](https://nodejs.org) |
| Card đồ họa | Không | NVIDIA giúp nhận diện giọng nhanh hơn; card ~8 GB thì dịch bằng model 9B |

Kiểm tra nhanh trong CMD, không báo lỗi là được:

```
python --version
python -m edge_tts --list-voices
```

### 2. Chạy app

1. Chạy `video-translator-pro.exe`.
2. Mở **Kiểm tra hệ thống**, bấm **Tải phần tối thiểu**: FFmpeg, Whisper (CPU) và model Whisper Base, tổng khoảng 240 MB. Có hiện tiến độ tải.
3. Muốn mạnh hơn thì vào **Cài đặt > Tài nguyên** để tải thêm:
   - Whisper GPU NVIDIA (~701 MB)
   - Model Whisper lớn hơn
   - Bộ dịch trên máy (llama.cpp ~37 MB + Qwen3.5 4B ~2,6 GB hoặc 9B ~5,4 GB)

   Thiếu gì thì lần chạy đầu app cũng tự tải.

### 3. Sử dụng

1. Ở trang chính, **chọn file video** (.mp4 / .mkv) hoặc **dán link YouTube**. Video YouTube được tải về `Videos\VideoTranslatorPro`.
2. Chọn ngôn ngữ nguồn/đích, phong cách dịch và chế độ phụ đề.
3. Chạy từng bước hoặc bấm **Chạy tất cả**:

   | Bước | Việc | Kết quả (cùng thư mục với video) |
   |---|---|---|
   | 1 | Nhận diện giọng nói | `<video>_original.srt` |
   | 2 | Dịch | `<video>_translated.srt` |
   | 3 | Thuyết minh + ghép | `<video>_translated.mp4` |

Trong lúc chạy, các menu được khóa lại. Muốn chỉnh bản dịch thì sửa tay file `_translated.srt` rồi chạy riêng Bước 3.

### 4. Cài đặt chính

- **Dịch thuật**
  - *Dịch trên máy* (mặc định): app tự chọn model. Máy có card NVIDIA dùng Qwen3.5 9B, không thì 4B. Lần đầu nạp model mất khoảng 40 giây. Bộ dịch tự tắt khi đóng app và nhường VRAM cho Whisper.
  - *Dịch qua API*: điền Base URL, tên model và API key, rồi bấm Test.
- **Giọng đọc**: Edge-TTS (mặc định Hoài My, tốc độ +10%) hoặc Google TTS. Có nút nghe thử.
- **Tài nguyên**: chia 4 nhóm (Whisper, FFmpeg, model Whisper, bộ dịch trên máy); tải hoặc xóa từng món.

Model Whisper: to hơn thì nhận diện chính xác hơn nhưng chậm hơn.

| Model | Dung lượng | Ghi chú |
|---|---|---|
| Tiny | ~74 MB | Rất nhẹ, kém chính xác |
| **Base** | ~141 MB | Mặc định, nhẹ, nhanh |
| Small | ~465 MB | Cân bằng |
| Medium | ~1,4 GB | Chính xác, chậm nếu không có GPU |
| Large v3 Turbo | ~1,5 GB | Gần bằng Large v3 mà nhanh hơn nhiều (nên dùng nếu có GPU) |
| Large v3 | ~2,9 GB | Chính xác nhất, rất nặng |

### 5. Dữ liệu lưu ở đâu

Mọi thứ nằm trong `%LOCALAPPDATA%\VideoTranslatorPro`. Mỗi máy có cấu hình riêng.

```
config.json   cấu hình (kể cả API key, không nằm trong repo)
tools\        ffmpeg, whisper-cuda / whisper-cpu, llama
models\       model Whisper (.bin)
llm\          model dịch (.gguf)
cache\        giọng đọc đã tạo (dùng lại khi chạy lại)
```

### 6. Lỗi thường gặp

| Lỗi | Cách xử lý |
|---|---|
| `python not found` / lỗi TTS | Cài lại Python, tích "Add Python to PATH", rồi `pip install edge-tts` |
| "máy chủ giọng đọc Microsoft không trả về âm thanh" | Máy chủ Edge-TTS chập chờn. App tự thử lại 6 lần; nếu vẫn lỗi lúc rút gọn câu thì giữ câu gốc. Thường không cần làm gì |
| YouTube báo 403 / lỗi tải | Cài Node.js (hoặc Deno) rồi `pip install -U "yt-dlp[default]"` |
| `whisper CLI error`, lỗi FFmpeg | Xóa rồi tải lại món đó trong Cài đặt > Tài nguyên |
| Tải tài nguyên thất bại | Kiểm tra mạng rồi chạy lại; phần đã tải xong được giữ và tải tiếp |
| Dịch trên máy rất chậm | Máy không có card đồ họa đủ VRAM; chọn Qwen3.5 4B hoặc dịch qua API |

---

## Dành cho dev

### Yêu cầu

- Go 1.26+
- Wails CLI v2: `go install github.com/wailsapp/wails/v2/cmd/wails@latest`
- Không cần Node.js: frontend là JS thuần, không có bước build.

### Cấu trúc

| Đường dẫn | Nội dung |
|---|---|
| `app.go` | Hàm Go bind ra frontend (các bước, kiểm tra hệ thống, cấu hình) |
| `llm_app.go` | Bật/tắt `llama-server` cho chế độ dịch trên máy |
| `resources_app.go`, `resources/` | Danh mục tài nguyên + tải (tải tiếp khi đứt), giải nén, xóa |
| `pipeline/` | Whisper, dịch, TTS, ghép FFmpeg, tải YouTube |
| `config/` | Đọc/ghi `config.json` trong thư mục dữ liệu |
| `frontend/dist/` | **Mã nguồn giao diện thật** (`index.html`, `style.css`, `src/main.js`, font/icon trong `vendor/`) |

### Lệnh

```
wails dev                         # chạy dev, tự build lại khi sửa .go
go test ./...                     # test
go test -tags live ./resources    # test tải thật từ mạng
wails build -webview2 embed       # build -> build\bin\video-translator-pro.exe
```

Frontend được nhúng vào exe, nên khi phát hành chỉ cần mang file `video-translator-pro.exe` (và `SETUP.txt`).

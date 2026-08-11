
 VIDEO TRANSLATOR PRO — HƯỚNG DẪN CÀI ĐẶT

File này gồm 2 phần:
  [A] Dành cho DEV     — build / sửa code / chạy dev mode
  
  [B] Dành cho NGƯỜI DÙNG — chỉ cần chạy app .exe trên máy mới


----------------------------------------------------------------
 [A] PHẦN DÀNH CHO DEV


A1. Yêu cầu môi trường
----------------------------------------------------------------
- Go 1.21+           : https://go.dev/dl/
- Wails CLI v2       : go install github.com/wailsapp/wails/v2/cmd/wails@latest
- (Không cần Node.js — frontend là JS thuần, không có bước build,
  wails.json để trống "frontend:build")

A2. Cấu trúc project — chỗ nào sửa gì
----------------------------------------------------------------
- app.go                       : Các hàm Go bind ra frontend (RunStep1/2/3, StartPipeline, config...)
- pipeline/                    : Logic xử lý (whisper.go, translate.go, tts.go, ffmpeg.go, srt.go, utils.go)
- config/config.go             : Struct config + đọc/ghi %APPDATA%\VideoTranslatorPro\config.json
- frontend/dist/               : ĐÂY LÀ SOURCE THẬT (index.html, style.css, src/main.js)
                                 Sửa giao diện thì sửa trực tiếp trong dist/.
- frontend/src/main.js         : Bản copy đồng bộ từ dist (giữ giống nhau, hoặc xóa nếu không cần)
- whisper/                     : whisper-cli.exe + DLL + các model .bin + ffmpeg.exe (asset, không nằm trong exe)

A3. Chạy dev mode
----------------------------------------------------------------
    cd C:\Users\Admin\Desktop\Auto-Sub
    wails dev

A4. Build file .exe phát hành
----------------------------------------------------------------
    wails build -webview2 embed

- Kết quả: build\bin\video-translator-pro.exe
- Cờ "-webview2 embed" nhúng sẵn WebView2 bootstrapper để máy
  người dùng chưa có WebView2 vẫn tự cài được (khuyên dùng).
- Frontend (dist/) được nhúng thẳng vào exe qua go:embed,
  KHÔNG cần mang theo folder frontend khi phát hành.

A5. Đóng gói mang sang máy khác — gói khuyến nghị
----------------------------------------------------------------
Tạo 1 folder phát hành gồm:

    VideoTranslatorPro\
    ├── video-translator-pro.exe      (từ build\bin)
    ├── SETUP.txt                     (file này)
    └── whisper\
        ├── whisper-cli.exe
        ├── *.dll                     (toàn bộ DLL trong folder whisper)
        ├── ffmpeg.exe
        ├── ffprobe.exe               (đã có sẵn trong folder whisper)
        └── ggml-*.bin                (chọn model nào ship model đó, xem B4)

Ghi chú về ffprobe:
  Bước 3 (TTS + ghép video) dùng ffprobe để đo thời lượng audio,
  giúp tua giọng đọc khớp thời gian phụ đề. Code tự tìm ffprobe.exe
  cùng thư mục với ffmpeg.exe; nếu không có thì fallback sang
  ffprobe trong PATH của máy. Folder whisper\ đã kèm sẵn ffprobe.exe
  nên chỉ cần copy nguyên folder là đủ.

Những thứ KHÔNG bundle được, người dùng phải tự cài (xem phần B):
  - Python + edge-tts (TTS gọi "python -m edge_tts")
  - LLM API endpoint (9router/LM Studio/OpenAI-compatible)


----------------------------------------------------------------
 [B] PHẦN DÀNH CHO NGƯỜI DÙNG


B1. Máy cần có gì
----------------------------------------------------------------
1) Windows 10/11 64-bit
2) WebView2 Runtime — Win 11 có sẵn; Win 10 nếu app không mở được
   thì app sẽ tự gợi ý cài (hoặc tải tại:
   https://developer.microsoft.com/microsoft-edge/webview2/ )
3) Python 3.8+ — tải tại https://www.python.org/downloads/
   *** Khi cài NHỚ TÍCH Ô "Add Python to PATH" ***
4) (Tùy chọn) GPU NVIDIA — nếu máy có GPU NVIDIA, app tự động dùng
   GPU để tăng tốc Bước 1 (nhận diện giọng nói), không cần cấu hình
   thêm. Máy không có GPU thì dùng CPU bình thường.
5) Gói giọng đọc — mở CMD/PowerShell chạy:

       pip install edge-tts

   (Tùy chọn thêm nếu muốn dùng giọng Google thay Edge:
       pip install gtts )

B2. Kiểm tra nhanh sau khi cài
----------------------------------------------------------------
Mở CMD, gõ từng lệnh — không báo lỗi là OK:

    python --version
    python -m edge_tts --list-voices

B3. Cấu hình lần đầu (trong app, mất ~1 phút)
----------------------------------------------------------------
Mở app → vào Settings (thanh bên trái):

1) LLM Translation (dịch thuật):
   - Base URL : endpoint dạng OpenAI, ví dụ http://localhost:8080/v1
   - Model    : tên model (vd: gpt-4o, grok-2...)
   - API Key  : nếu server yêu cầu (không thì để trống)
   - Bấm nút Test để kiểm tra kết nối.

2) Đường dẫn công cụ (Tool Paths):
   - Whisper  : trỏ tới whisper\whisper-cli.exe
   - FFmpeg   : trỏ tới whisper\ffmpeg.exe
     (ffprobe.exe đã kèm sẵn cùng thư mục, không cần làm gì thêm)
   - Model    : trỏ tới 1 file ggml-*.bin (xem B4 để chọn)

3) Giọng đọc (TTS):
   - Engine Edge, giọng mặc định vi-VN-HoaiMyNeural, tốc độ +20%
   - Có nút nghe thử trước khi lưu.

4) Bấm Save Configuration.

Cấu hình lưu tại %APPDATA%\VideoTranslatorPro\config.json
(mỗi máy cấu hình riêng, mang app sang máy mới thì cấu hình lại).

B4. Chọn model Whisper nào?
----------------------------------------------------------------
Model to hơn = nhận diện chính xác hơn nhưng chậm và tốn RAM hơn.
Chọn 1 file .bin trong Settings tùy nhu cầu, đổi lúc nào cũng được:

    ggml-tiny.bin      (~75 MB)  — rất nhanh, độ chính xác thấp, để test
    ggml-base.bin     (~150 MB)  — nhanh, chấp nhận được với audio rõ
    ggml-small.bin    (~500 MB)  — cân bằng cho máy yếu
    ggml-medium.bin   (~1.5 GB)  — KHUYÊN DÙNG: chính xác tốt, tốc độ ổn
    ggml-large-v3.bin  (~3 GB)   — chính xác nhất, chậm, cần máy khỏe

Nếu máy có GPU NVIDIA: Bước 1 tự động chạy trên GPU, nhanh hơn đáng
kể so với CPU (ggml-large-v3 trên RTX 4060 nhanh hơn ~4-5x so với CPU).

Tải thêm model khác tại:
    https://huggingface.co/ggerganov/whisper.cpp/tree/main

B5. Sử dụng
----------------------------------------------------------------
1) Bấm vào ô chọn file ở trang chính để chọn video (.mp4 / .mkv).
2) Chọn ngôn ngữ Nguồn / Đích.
3) Chạy từng bước hoặc bấm "Chạy tất cả (Run All)":
   - Bước 1: Nhận diện giọng nói  → tạo <video>_original.srt
   - Bước 2: Dịch thuật           → tạo <video>_translated.srt
   - Bước 3: Thuyết minh + ghép   → tạo <video>_translated.mp4
4) File kết quả nằm CÙNG THƯ MỤC với video gốc.

Mẹo: đã chạy xong Bước 1/2 rồi thì lần sau chỉ cần chạy lại bước
sau đó (vd sửa file .srt dịch bằng tay rồi chạy riêng Bước 3).

B6. Lỗi thường gặp
----------------------------------------------------------------
- "TTS Error / python not found"
    → Python chưa cài hoặc chưa tích "Add to PATH". Cài lại Python.
- "whisper CLI error"
    → Sai đường dẫn whisper-cli.exe hoặc chưa chọn file model .bin.
- "ffprobe error"
    → Thiếu ffprobe.exe cạnh ffmpeg.exe VÀ máy cũng không có ffmpeg
      trong PATH. Copy lại ffprobe.exe từ gói phát hành vào folder whisper\.
- "API Error" khi Test LLM
    → Server LLM chưa chạy / sai Base URL / sai API key.
- Dịch bị chậm
    → Bình thường: app dịch theo lô 40 dòng, video dài sẽ lâu.

# Thiết kế giao diện web vận hành

## Hệ thống Giám sát và Cấu hình Server

| Thông tin | Nội dung |
| :---- | :---- |
| Phiên bản tài liệu | 1.0 |
| Ngày lập | 02/01/2027 |
| Tài liệu gốc | [SRS_v2.md](SRS_v2.md), phiên bản 1.1 |
| Quy tắc cho Google Stitch | [DESIGN.md](DESIGN.md) |
| Thư viện giao diện | Ant Design |
| Chế độ màu mặc định | Tối, kèm bảng màu sáng |

---

## 1. Phạm vi và nguyên tắc

Tài liệu mô tả giao diện của 8 màn hình web React trong mục 4.1 của SRS. Các dashboard Grafana giữ giao diện gốc và không thuộc phạm vi thiết kế. Nếu có mâu thuẫn, SRS được ưu tiên.

### 1.1. Mức ưu tiên

Tài liệu bao gồm yêu cầu **Bắt buộc** và **Nên có**. Nội dung không ghi nhãn được hiểu là Bắt buộc. Các mục UX-01 đến UX-09 không có cột ưu tiên trong SRS nên được xếp vào Bắt buộc. Những chi tiết do tài liệu này bổ sung được ghi là **Đề xuất thiết kế**.

| Mã | Tính năng Nên có | Màn hình |
| :---- | :---- | :---- |
| AUTH-07 | Admin đặt lại mật khẩu cho người dùng khác | UI-09 |
| SVC-10 | So sánh khác biệt giữa hai phiên bản cấu hình | UI-06 |
| CTR-07 | Nhóm container theo dự án Docker Compose | UI-07 |
| AUD-04 | Xuất audit log ra CSV | UI-10 |
| UX-10 | Chuyển chế độ sáng/tối | Khung chung, UI-11 |

Các yêu cầu Nên có MON-07, LOG-07, ALR-07 và ALR-08 thực hiện trên Grafana.

Không thiết kế các yêu cầu Có thể có: xác thực hai lớp (AUTH-08), biểu mẫu sửa tham số cấu hình (SVC-11) và thao tác trên nhiều container (CTR-08).

### 1.2. Ngoài phạm vi giao diện

- Biểu đồ CPU, RAM, ổ đĩa, mạng, số cảnh báo đang mở, trình xem log và chuông thông báo cảnh báo.
- Bộ chọn nhiều máy chủ, terminal web, ô nhập lệnh hoặc đường dẫn file tùy ý.
- Tạo, xóa container, quản lý image, volume, network và hiển thị biến môi trường.
- Đăng ký tài khoản, quên mật khẩu tự phục vụ, đăng nhập bằng tài khoản bên thứ ba.
- Chỉnh sửa allowlist, sửa hoặc xóa audit log, xóa người dùng.
- Tính năng AI.

### 1.3. Nguyên tắc thiết kế

1. Trạng thái và thao tác là trọng tâm. Phần lớn diện tích dùng tông trung tính.
2. Mỗi khu vực có tối đa một nút chính tô màu xanh.
3. Thao tác nguy hiểm luôn qua hộp xác nhận nêu rõ đối tượng và hậu quả.
4. Mọi lối sang Grafana đều cho biết sẽ mở giao diện khác và cần đăng nhập riêng.
5. Mobile ưu tiên xem trạng thái và khởi động lại container. Sửa cấu hình dài ưu tiên desktop.

---

## 2. Nền tảng thiết kế

### 2.1. Bảng màu

Độ tương phản được tính theo WCAG 2.x trên nền thẻ, riêng chữ trên nút tính trên nền nút. Chữ thường phải đạt tối thiểu 4.5:1.

| Biến | Vai trò | Tối | Tương phản | Sáng | Tương phản |
| :---- | :---- | :---- | :---- | :---- | :---- |
| `bg/page` | Nền trang | `#0F172A` | | `#F8FAFC` | |
| `bg/card` | Nền thẻ, bảng, thanh bên, hộp thoại | `#1E293B` | | `#FFFFFF` | |
| `border/default` | Viền thẻ, đường kẻ bảng | `#334155` | | `#E2E8F0` | |
| `border/control` | Viền ô nhập và nút viền | `#64748B` | 3.07 | `#64748B` | 4.76 |
| `text/primary` | Chữ chính | `#F1F5F9` | 13.35 | `#0F172A` | 17.85 |
| `text/secondary` | Chữ phụ, gợi ý trong ô nhập | `#94A3B8` | 5.71 | `#475569` | 7.58 |
| `action/primary` | Nền nút chính, chữ trắng | `#2563EB` | 5.17 | `#2563EB` | 5.17 |
| `action/primary-hover` | Nền nút chính khi rê chuột | `#1D4ED8` | 6.70 | `#1D4ED8` | 6.70 |
| `action/danger` | Nền nút nguy hiểm, chữ trắng | `#DC2626` | 4.83 | `#DC2626` | 4.83 |
| `action/danger-hover` | Nền nút nguy hiểm khi rê chuột | `#B91C1C` | 6.47 | `#B91C1C` | 6.47 |
| `action/link` | Liên kết, mục đang chọn, viền focus | `#60A5FA` | 5.75 | `#1D4ED8` | 6.70 |
| `status/success` | Đang chạy, thành công | `#4ADE80` | 8.40 | `#166534` | 7.13 |
| `status/warning` | Đang xử lý, cảnh báo | `#FBBF24` | 8.76 | `#92400E` | 7.09 |
| `status/error` | Lỗi, thất bại | `#F87171` | 5.29 | `#B91C1C` | 6.47 |
| `status/stopped` | Đã dừng, trung tính | `#CBD5E1` | 9.85 | `#475569` | 7.58 |

Nền nhạt cho nhãn trạng thái, hộp thông báo và mục đang chọn:

| Biến | Tối | Tương phản với chữ cùng tông | Sáng | Tương phản với chữ cùng tông |
| :---- | :---- | :---- | :---- | :---- |
| `bg/selected` | `#1E3A5F` | 4.52 | `#EFF6FF` | 6.16 |
| `bg/success` | `#14352A` | 7.66 | `#DCFCE7` | 6.49 |
| `bg/warning` | `#3A2E14` | 7.96 | `#FEF3C7` | 6.37 |
| `bg/error` | `#3F1D24` | 5.37 | `#FEE2E2` | 5.30 |
| `bg/stopped` | `#334155` | 6.97 | `#F1F5F9` | 6.92 |

Quy tắc dùng màu:

- Xanh lá, vàng và đỏ chỉ dùng cho trạng thái và hậu quả của thao tác.
- "Đã dừng" dùng màu xám vì người vận hành có thể chủ động dừng. Màu đỏ dành cho lỗi.
- Không dùng `#2563EB` làm màu chữ trên nền tối. Liên kết dùng `action/link`.
- Không đặt `text/secondary` trên `#334155` ở chế độ tối vì chỉ đạt 4.04:1. Chữ trên `bg/selected` dùng `action/link` hoặc `text/primary`.
- `border/default` chỉ để phân tách khối. Ô nhập dùng `border/control` để đạt tối thiểu 3:1.
- Trạng thái rê chuột làm nền nút đậm hơn để giữ tương phản với chữ trắng.

### 2.2. Kiểu chữ

Giao diện dùng **Inter**, nội dung kỹ thuật dùng **JetBrains Mono**. Cả hai hỗ trợ tiếng Việt. Nên tự lưu trữ font cùng frontend để dễ cấu hình CSP theo SEC-05.

| Kiểu | Cỡ / dòng | Độ đậm | Dùng cho |
| :---- | :---- | :---- | :---- |
| Tiêu đề trang, số liệu | 24 / 32 px | 600 | Tiêu đề màn hình, số trên thẻ tổng quan |
| Tiêu đề khối | 16 / 24 px | 600 | Tiêu đề thẻ, hộp thoại |
| Nội dung | 14 / 22 px | 400 | Văn bản, bảng, nút (500) |
| Chú thích | 12 / 18 px | 400 | Thời gian, nhãn trạng thái (500), gợi ý |
| Mã | 14 / 22 px | 400 | Trình soạn thảo cấu hình |
| Mã nhỏ | 12 / 18 px | 400 | Tên image, IP, cổng, checksum |
| Ô nhập mobile | 16 / 24 px | 400 | Tránh Safari iOS tự phóng to |

Số liệu và thời gian dùng chữ số đều nhau (`tabular-nums`). Tiêu đề và nút chỉ viết hoa chữ đầu.

### 2.3. Khoảng cách, bo góc và độ nổi

| Hạng mục | Giá trị |
| :---- | :---- |
| Thang khoảng cách | 4, 8, 12, 16, 24, 32 px |
| Giữa biểu tượng và chữ | 8 px |
| Giữa các trường biểu mẫu, giữa các thẻ | 16 px |
| Đệm trong thẻ | 24 px desktop, 16 px mobile |
| Lề nội dung | 24 px desktop, 16 px mobile |
| Chiều cao nút, ô nhập | 32 px desktop, 44 px mobile |
| Bo góc | 6 px cho nút, ô nhập, nhãn; 8 px cho thẻ, bảng, hộp thoại |
| Phân lớp | Nền và viền 1 px. Chỉ menu nổi, thông báo và hộp thoại có bóng đổ |

Biểu tượng dùng bộ `@ant-design/icons`, kiểu Outlined, cỡ 16 px.

### 2.4. Áp dụng vào Ant Design

Cấu hình qua `ConfigProvider` với `locale={vi_VN}`. Chế độ tối dùng `theme.darkAlgorithm`.

| Biến | Token Ant Design |
| :---- | :---- |
| `bg/page` | `colorBgLayout` |
| `bg/card` | `colorBgContainer`, `colorBgElevated` |
| `border/default` | `colorBorderSecondary`, `colorSplit` |
| `border/control` | `colorBorder` |
| `text/primary`, `text/secondary` | `colorText`, `colorTextSecondary`, `colorTextPlaceholder` |
| `action/primary` | `colorPrimary` |
| `action/primary-hover` | `colorPrimaryHover`, `colorPrimaryActive` |
| `action/link` | `colorLink`, `colorPrimaryText` |
| `status/*`, `bg/*` | `colorSuccess`, `colorWarning`, `colorError` và các token `Bg` tương ứng |
| Kiểu chữ, bo góc | `fontFamily`, `fontFamilyCode`, `fontSize`, `borderRadius`, `borderRadiusLG` |

- `darkAlgorithm` tự biến đổi màu gốc. Cần kiểm tra màu thực tế sau khi áp dụng và ghi đè token cụ thể nếu bị lệch.
- Nút nguy hiểm dùng token riêng của `Button` để nền là `#DC2626`.
- Trên mobile đặt `controlHeight` bằng 44. Với `Switch`, `Checkbox` và nút chỉ có biểu tượng, mở rộng vùng chạm lên 44 x 44 px.
- **Nên có (UX-10):** nút chuyển chế độ nằm trong menu tài khoản và trên UI-11. Lựa chọn lưu trong `localStorage` và được áp dụng trước lần vẽ đầu tiên. CodeMirror đổi theme cùng lúc.

---

## 3. Khung chung và điều hướng

### 3.1. Desktop (từ 1024 px)

Khung thiết kế chuẩn 1440 px. Thanh bên cố định rộng 240 px.

- Trên cùng: tên ứng dụng "Ops Console" (tên tạm) và tên máy chủ.
- Menu chính: Tổng quan, Dịch vụ, Container, Người dùng, Nhật ký thao tác.
- Tách bằng đường kẻ: "Mở Grafana" kèm biểu tượng mở ra ngoài và dòng phụ "Cần đăng nhập riêng".
- Dưới cùng: tên đăng nhập và vai trò. Bấm vào mở menu gồm Tài khoản cá nhân, Chế độ sáng/tối (Nên có) và Đăng xuất.

Nội dung gồm tiêu đề trang bên trái, thao tác chính bên phải, sau đó là bộ lọc và dữ liệu. Trang chi tiết có breadcrumb.

### 3.2. Mobile (từ 360 px)

- Thanh trên cao 56 px gồm nút menu, tiêu đề trang và nút tài khoản.
- Menu mở bằng ngăn kéo từ bên trái, giữ nguyên các mục như desktop.
- Nội dung một cột. Bảng chuyển thành danh sách thẻ. Trang không cuộn ngang.
- Mọi vùng chạm tối thiểu 44 x 44 px, cách nhau ít nhất 8 px.
- Hộp xác nhận, bộ lọc và menu thao tác mở dạng popup trượt từ dưới lên (bottom sheet). Biểu mẫu, xem và so sánh phiên bản mở toàn màn hình.
- Tên dài và tên image được xuống dòng hoặc cắt giữa, trang chi tiết hiển thị đầy đủ.

Từ 768 đến 1023 px dùng menu thu gọn như mobile và có thể xếp thẻ thành hai cột. Hộp thoại ở khoảng này giữ dạng desktop.

**Bottom sheet (dưới 768 px)**

- Rộng toàn màn hình, cao theo nội dung và tối đa 85% chiều cao màn hình. Nội dung dài hơn thì cuộn bên trong, nhóm nút luôn hiện.
- Chỉ bo hai góc trên 8 px, có thanh kéo ở mép trên và lớp phủ tối phía sau.
- Các nút rộng toàn bộ, xếp dọc. Nút xác nhận ở trên, nút "Hủy" ở dưới cùng để giảm bấm nhầm.
- Chừa khoảng an toàn phía dưới theo `env(safe-area-inset-bottom)`.
- Đóng bằng nút "Hủy", chạm ra ngoài hoặc vuốt xuống. Khóa các cách đóng này khi thao tác đang chạy.
- Không đặt ô nhập văn bản trong bottom sheet để bàn phím ảo không che nội dung.

**Dạng toàn màn hình (dưới 768 px)**

- Thanh trên có nút đóng và tiêu đề. Nút lưu nằm ngay sau trường cuối cùng của biểu mẫu.
- Nếu đã nhập dữ liệu, đóng biểu mẫu sẽ hỏi xác nhận.

### 3.3. Đường dẫn đề xuất

| Màn hình | Đường dẫn |
| :---- | :---- |
| UI-01 | `/login` |
| UI-02 | `/` |
| UI-05 | `/services`, `/services/:name` |
| UI-06 | `/services/:name/config` |
| UI-07 | `/containers`, `/containers/:name` |
| UI-09 | `/users` |
| UI-10 | `/audit-logs` |
| UI-11 | `/account` |

Bộ lọc, từ khóa và số trang lưu trên query string (UX-09), ví dụ `/containers?status=running&q=web`.

---

## 4. Phân quyền hiển thị

| Thành phần | Admin | Operator | Viewer |
| :---- | :---- | :---- | :---- |
| Tổng quan, Dịch vụ, Container, Tài khoản cá nhân | Hiện | Hiện | Hiện |
| Người dùng, Nhật ký thao tác | Hiện | Ẩn | Ẩn |
| Mở Grafana, Xem metric trên Grafana | Hiện | Hiện | Hiện |
| Xem log trên Grafana | Hiện | Hiện, trừ log container lõi | Ẩn |
| Khởi động, Dừng, Khởi động lại | Hiện | Hiện | Ẩn |
| Công tắc tự khởi động | Hiện | Chỉ xem trạng thái | Chỉ xem trạng thái |
| Lối vào trang cấu hình | "Cấu hình" | "Xem cấu hình" | Ẩn |
| Trình soạn thảo | Sửa được | Chỉ đọc | Không truy cập |
| Kiểm tra, Áp dụng, Khôi phục | Hiện | Ẩn | Ẩn |
| Lịch sử và so sánh phiên bản (Nên có) | Hiện | Hiện | Không truy cập |

- Thao tác không có quyền thì ẩn. Thao tác có quyền nhưng tạm thời không dùng được thì vô hiệu hóa kèm lý do.
- Truy cập trực tiếp đường dẫn không có quyền sẽ hiện trang "Bạn không có quyền truy cập trang này" với nút "Về trang tổng quan".
- Ẩn nút chỉ hỗ trợ trải nghiệm. Backend kiểm tra quyền cho mọi API.
- Vai trò hiển thị bằng nhãn trung tính để không lẫn với màu trạng thái.

---

## 5. Bộ thành phần

| Thành phần | Ant Design | Quy tắc |
| :---- | :---- | :---- |
| Khung trang | `Layout`, `Layout.Sider`, `Menu`, `Drawer` | Mục đang chọn có nền `bg/selected` |
| Nút chính | `Button type="primary"` | Một nút mỗi khu vực |
| Nút phụ | `Button` mặc định | Dạng viền, dùng cho thao tác trong bảng |
| Nút nguy hiểm | `Button type="primary" danger` | Chỉ trong hộp xác nhận |
| Nhãn trạng thái | `Tag` | Nền nhạt, biểu tượng và chữ |
| Ô nhập | `Form`, `Input`, `Input.Password`, `Select` | Nhãn luôn nằm trên ô, lỗi nằm dưới ô |
| Bộ lọc | `Input`, `Select`, `DatePicker.RangePicker` | Có nút "Xóa bộ lọc" khi đang lọc |
| Bảng | `Table` | Thao tác ở cột cuối, không có ô chọn nhiều dòng |
| Thẻ số liệu | `Card`, `Statistic` | Cả thẻ là một liên kết |
| Thông tin chi tiết | `Descriptions` | Hai cột desktop, một cột mobile |
| Hộp xác nhận | `Modal`, dưới 768 px dùng `Drawer placement="bottom"` | Xem mục 5.3 |
| Biểu mẫu bật lên | `Modal`, dưới 768 px dùng `Drawer` toàn màn hình | Xem mục 3.2 |
| Thông báo nhanh | `message`, `notification` | Thành công tự ẩn sau 4 giây. Lỗi giữ đến khi đóng |
| Thông báo tại chỗ | `Alert` | Dùng cho lỗi cần đọc kỹ |
| Khung chờ | `Skeleton` | Giữ đúng hình dạng nội dung |
| Rỗng | `Empty` | Nêu lý do và bước tiếp theo nếu có |
| Lỗi tải | `Result` hoặc `Alert` | Kèm nút "Thử lại" |
| Trình soạn thảo | CodeMirror | Số dòng, tô màu cú pháp Nginx, nội dung dạng văn bản |
| So sánh (Nên có) | `@codemirror/merge` | Dòng thêm có dấu `+`, dòng xóa có dấu `-` |

### 5.1. Nhãn trạng thái

Tên trạng thái gốc dưới đây là đề xuất, cần khớp với giá trị API.

| Đối tượng | Giá trị | Nhãn | Màu | Biểu tượng |
| :---- | :---- | :---- | :---- | :---- |
| Dịch vụ, container | `active`, `running` | Đang chạy | success | `CheckCircleOutlined` |
| Dịch vụ, container | `inactive`, `exited`, `created` | Đã dừng | stopped | `MinusCircleOutlined` |
| Dịch vụ, container | `failed`, `dead` | Lỗi | error | `CloseCircleOutlined` |
| Dịch vụ, container | `activating`, `deactivating`, `restarting` hoặc đang gửi lệnh | Đang xử lý | warning | `LoadingOutlined` |
| Container | `paused` | Tạm dừng | stopped | `PauseCircleOutlined` |
| Container | Không xác định | Không rõ | stopped | `QuestionCircleOutlined` |
| Container lõi | | Được bảo vệ | stopped | `LockOutlined` |
| Healthcheck | `healthy` / `unhealthy` / `starting` | Khỏe mạnh / Không khỏe / Đang kiểm tra | success / error / warning | Tương ứng |
| Tự khởi động | `enabled` / `disabled` | Bật / Tắt | trung tính | |
| Người dùng | | Hoạt động / Đã khóa | success / stopped | `CheckCircleOutlined` / `LockOutlined` |
| Audit | | Thành công / Thất bại / Bị từ chối | success / error / warning | Tương ứng |

### 5.2. Thao tác theo trạng thái

| Trạng thái | Thao tác hiển thị |
| :---- | :---- |
| Đang chạy | Khởi động lại, Dừng |
| Đã dừng | Khởi động |
| Lỗi | Khởi động, Khởi động lại (chỉ thao tác Agent cho phép) |
| Đang xử lý | Vô hiệu hóa mọi thao tác trên đối tượng đó |
| Được bảo vệ | Không có nút, thay bằng nhãn "Được bảo vệ" |

"Khởi động" chạy ngay. "Dừng" và "Khởi động lại" cần xác nhận. Trong lúc xử lý, nút vừa bấm hiện vòng quay và các thao tác khác trên cùng đối tượng bị khóa (UX-06, CTR-06).

### 5.3. Hộp xác nhận (UX-05)

Tiêu đề nêu hành động và đối tượng, nội dung nêu hậu quả, nút xác nhận lặp lại động từ. Focus mặc định ở nút "Hủy".

| Thao tác | Tiêu đề | Hậu quả | Nút |
| :---- | :---- | :---- | :---- |
| Dừng | Dừng container `demo-web`? | Container sẽ ngừng phục vụ cho đến khi được khởi động lại. | Dừng container |
| Khởi động lại | Khởi động lại container `demo-web`? | Container sẽ gián đoạn trong lúc khởi động lại. | Khởi động lại |
| Áp dụng cấu hình | Áp dụng cấu hình cho `nginx-demo`? | Dịch vụ sẽ nạp lại. Nếu dịch vụ lỗi, hệ thống tự khôi phục bản trước. | Áp dụng |
| Khôi phục | Khôi phục phiên bản 3? | Nội dung được kiểm tra lại, áp dụng và lưu thành phiên bản mới. | Khôi phục |
| Khóa tài khoản | Khóa tài khoản `operator01`? | Người dùng bị đăng xuất ngay và không thể đăng nhập. | Khóa tài khoản |
| Đặt lại mật khẩu (Nên có) | Đặt lại mật khẩu cho `operator01`? | Các phiên cũ bị hủy và người dùng phải đổi mật khẩu ở lần đăng nhập tới. | Đặt lại mật khẩu |
| Rời trang | Rời trang khi chưa áp dụng? | Các thay đổi trong trình soạn thảo sẽ bị mất. | Rời trang (nút hủy: "Ở lại") |

Dịch vụ dùng cùng mẫu câu với container.

### 5.4. Liên kết Grafana

Mở trong tab mới với `rel="noopener noreferrer"`, có biểu tượng `ExportOutlined`. Nhãn gồm "Mở Grafana", "Xem metric trên Grafana" và "Xem log trên Grafana". Web vận hành không phụ thuộc vào tình trạng Grafana (NFR-07).

---

## 6. Thiết kế màn hình

### 6.1. UI-01 Đăng nhập

**Bắt buộc:** AUTH-01, AUTH-02, AUTH-03, AUTH-06.

- **Desktop:** thẻ rộng 400 px giữa màn hình, không có thanh bên. Gồm tên ứng dụng, tiêu đề "Đăng nhập", ô "Tên đăng nhập", ô "Mật khẩu" có nút hiện/ẩn và nút "Đăng nhập". Dòng phụ: "Liên hệ quản trị viên nếu bạn chưa có tài khoản."
- **Mobile:** biểu mẫu rộng toàn bộ, căn trên để bàn phím ảo không che nút.
- Hỗ trợ trình quản lý mật khẩu bằng `autocomplete="username"` và `current-password`.

| Tình huống | Hiển thị |
| :---- | :---- |
| Bỏ trống | Lỗi dưới từng ô |
| Đang gửi | Nút bị khóa và hiện vòng quay |
| Sai thông tin hoặc tài khoản bị khóa | "Tên đăng nhập hoặc mật khẩu không đúng, hoặc tài khoản tạm thời không thể đăng nhập." |
| Quá nhiều yêu cầu (429) | "Bạn đã thử quá nhiều lần. Vui lòng thử lại sau." |
| Hết phiên | "Phiên đăng nhập đã hết hạn. Vui lòng đăng nhập lại." |
| Lỗi mạng hoặc máy chủ | "Không kết nối được máy chủ. Vui lòng thử lại." |
| Bắt buộc đổi mật khẩu | Chuyển thẳng tới biểu mẫu đổi mật khẩu, chỉ có thêm nút "Đăng xuất" |

Thành công thì vào UI-02 hoặc quay lại trang đang mở trước khi hết phiên.

### 6.2. UI-02 Tổng quan

**Bắt buộc:** MON-05, SVC-01, CTR-01.

- **Desktop:** tiêu đề "Tổng quan" kèm tên máy chủ. Hàng ba thẻ: "Dịch vụ lỗi", "Container đang chạy", "Container đã dừng". Bên dưới, cột 2/3 là danh sách dịch vụ lỗi (tên, mô tả, thời điểm đổi trạng thái), cột 1/3 là thẻ "Giám sát trên Grafana" mô tả metric, log, cảnh báo và có nút "Mở Grafana".
- **Mobile:** ba thẻ xếp dọc dạng gọn, số bên phải, sau đó đến danh sách lỗi và thẻ Grafana.
- Thẻ dẫn tới `/services?status=failed`, `/containers?status=running` và `/containers?status=stopped`.
- Danh sách dịch vụ lỗi lấy từ `GET /services` (Đề xuất thiết kế).
- Số dịch vụ lỗi chỉ tô đỏ khi lớn hơn 0. Khi bằng 0, danh sách hiện "Không có dịch vụ nào đang lỗi."
- Nếu một nguồn dữ liệu lỗi, chỉ khối đó báo lỗi và có nút "Thử lại". Không hiển thị số 0 thay cho dữ liệu thiếu.
- Với Viewer, mô tả thẻ Grafana chỉ nhắc metric và cảnh báo.

### 6.3. UI-05 Dịch vụ

**Bắt buộc:** SVC-01 đến SVC-03, CTR-06, LOG-01.

**Danh sách**

- **Desktop:** bảng gồm Tên (mô tả ở dòng dưới), Trạng thái, Tự khởi động, Đổi trạng thái lúc và Thao tác. Bấm tên để mở chi tiết.
- **Mobile:** mỗi dịch vụ một thẻ gồm tên, nhãn trạng thái, mô tả, tự khởi động, thời gian và hàng nút.
- Bộ lọc theo trạng thái là bắt buộc về mặt thiết kế để thẻ "Dịch vụ lỗi" hoạt động. Ô tìm theo tên là Đề xuất thiết kế.
- Trong danh sách, tự khởi động chỉ hiển thị "Bật" hoặc "Tắt" để tránh bấm nhầm.
- Rỗng: "Chưa có dịch vụ nào được khai báo để quản lý."

**Chi tiết**

- Đầu trang: tên, nhãn trạng thái, mô tả và nhóm nút thao tác.
- Khối thông tin: trạng thái, thời điểm đổi trạng thái, công tắc "Tự khởi động cùng hệ thống" kèm chữ Bật/Tắt.
- Khối cấu hình: nút "Cấu hình" hoặc "Xem cấu hình". Ẩn nếu dịch vụ không có file cấu hình.
- Khối Grafana: liên kết metric và log đã lọc theo tên dịch vụ.
- Mobile xếp các khối thành một cột, nút thao tác nằm ngay dưới tiêu đề.
- Thao tác thất bại hiển thị lý do do API trả về.

### 6.4. UI-06 Cấu hình dịch vụ

**Bắt buộc:** SVC-04 đến SVC-09, UX-08. **Nên có:** SVC-10.

**Desktop**

- Đầu trang: breadcrumb, tiêu đề "Cấu hình `nginx-demo`", phiên bản hiện tại và nhãn "Có thay đổi chưa áp dụng" khi cần.
- Cột trái 2/3: thanh công cụ gồm "Hủy thay đổi", "Kiểm tra" và "Áp dụng cấu hình"; trình soạn thảo cao khoảng 60% màn hình; khung kết quả kiểm tra ngay bên dưới.
- Cột phải 1/3: "Lịch sử phiên bản", mới nhất ở trên. Mỗi mục có số phiên bản, người sửa, thời gian, ghi chú, nhãn "Hiện tại", "Bản gốc" hoặc "Khôi phục từ v3".
- Đường dẫn file, nếu hiển thị, chỉ ở dạng chữ.
- Trên desktop, hộp xác nhận áp dụng có ô "Ghi chú thay đổi".

**Mobile**

Hai tab "Nội dung" và "Lịch sử". Có dòng nhắc nên sửa cấu hình dài trên desktop. Trình soạn thảo tự xuống dòng, ô "Ghi chú thay đổi" nằm ngay dưới trình soạn thảo, thanh nút dính ở đáy màn hình. Hộp xác nhận áp dụng chỉ gồm nội dung và nút.

**Xem và khôi phục phiên bản**

Chọn một phiên bản để mở nội dung chỉ đọc trong ngăn kéo bên phải (toàn màn hình trên mobile), kèm nút "Khôi phục phiên bản này". Phiên bản hiện tại không có nút khôi phục. Nếu đang có thay đổi chưa áp dụng, hộp xác nhận báo thêm rằng thay đổi đó sẽ mất.

**So sánh (Nên có, SVC-10)**

Chọn hai phiên bản hoặc so một phiên bản với bản đang sửa. Desktop hiển thị hai cột, mobile hiển thị gộp một cột. Phần đầu ghi số dòng thêm, xóa, sửa. Dòng sửa được đánh dấu bằng cả màu và ký hiệu.

**Operator:** trình soạn thảo chỉ đọc với nhãn "Chỉ xem" và nút "Sao chép nội dung".

| Tình huống | Hiển thị |
| :---- | :---- |
| Chưa thay đổi | "Áp dụng cấu hình" và "Hủy thay đổi" bị vô hiệu hóa |
| Đang kiểm tra | Nút "Kiểm tra" ở trạng thái chờ |
| Hợp lệ | "Cấu hình hợp lệ." |
| Sai cú pháp hoặc chỉ thị bị cấm | Khung lỗi liệt kê từng lỗi, ví dụ "Dòng 12: thiếu dấu `;`". Bấm vào lỗi để tới dòng đó nếu API trả số dòng. Ghi rõ "File đang chạy không thay đổi." |
| Đang áp dụng | Khóa trình soạn thảo, hiện "Đang áp dụng và kiểm tra dịch vụ…" |
| Thành công | "Đã áp dụng cấu hình và lưu phiên bản 6." Lịch sử được làm mới |
| Xung đột (409) | Cảnh báo "Cấu hình đã được thay đổi ở nơi khác." Có nút "Sao chép bản của tôi" và "Tải lại bản mới nhất". Không tự xóa nội dung đang sửa |
| Tự hoàn tác | "Dịch vụ gặp lỗi với cấu hình mới. Hệ thống đã khôi phục phiên bản 5." Kèm lý do. Nội dung vừa sửa vẫn nằm trong trình soạn thảo |
| Hoàn tác thất bại (Đề xuất thiết kế) | Lỗi nghiêm trọng, yêu cầu kiểm tra dịch vụ trực tiếp trên máy chủ |
| Rời trang khi chưa áp dụng | Hộp xác nhận. Khi đóng tab dùng cảnh báo mặc định của trình duyệt |

### 6.5. UI-07 Container

**Bắt buộc:** CTR-01 đến CTR-06, LOG-01, NFR-10. **Nên có:** CTR-07.

**Danh sách**

- **Desktop:** ô "Tìm theo tên container" và bộ lọc trạng thái. Bảng gồm Tên, Image, Trạng thái, Thời gian chạy và Thao tác.
- **Mobile:** ô tìm kiếm và bộ lọc nằm trên cùng. Mỗi thẻ có tên và trạng thái ở hàng đầu, image và thời gian chạy bên dưới, nút "Khởi động lại" và "Dừng" hiện ngay trên thẻ.
- Container đã dừng hiển thị "—" ở cột thời gian chạy.
- Container lõi có nhãn "Được bảo vệ" với giải thích "Container thuộc hệ thống quản trị nên không thể điều khiển." Trên mobile, giải thích này hiện thành chữ hoặc khi chạm.
- Không có kết quả lọc: "Không tìm thấy container phù hợp." kèm "Xóa bộ lọc".
- **Nên có (CTR-07):** công tắc "Nhóm theo dự án Compose". Mỗi nhóm có tiêu đề gồm tên dự án và số container, thu gọn được. Container không thuộc dự án nào vào nhóm "Không thuộc dự án". Không có thao tác cho cả nhóm.

**Chi tiết**

- Đầu trang: tên, nhãn trạng thái, nhãn healthcheck nếu có và nhóm nút thao tác.
- Khối thông tin: image, cổng, chính sách khởi động lại, thời điểm tạo, thời gian chạy. Không có healthcheck thì ẩn trường này.
- Khối Grafana: "Xem metric trên Grafana" và "Xem log trên Grafana".
- Container lõi: thông báo giải thích lý do được bảo vệ. Liên kết log chỉ hiện với Admin.
- Mobile xếp một cột, nút thao tác ngay dưới tiêu đề.

**Luồng NFR-10 (tối đa 4 thao tác từ Tổng quan)**

1. Bấm thẻ "Container đang chạy".
2. Nhập tên vào ô tìm kiếm (bỏ qua nếu container đã hiện).
3. Bấm "Khởi động lại" trên dòng hoặc thẻ.
4. Bấm "Khởi động lại" trong hộp xác nhận.

Vì giới hạn này, không giấu nút "Khởi động lại" trong menu phụ.

### 6.6. UI-09 Người dùng

**Bắt buộc:** AUTH-05. **Nên có:** AUTH-07.

- **Desktop:** nút "Tạo người dùng" ở đầu trang. Bảng gồm Tên đăng nhập, Vai trò, Trạng thái và Thao tác ("Sửa", "Khóa" hoặc "Mở khóa").
- **Mobile:** danh sách thẻ. "Sửa" hiện trực tiếp, các thao tác còn lại nằm trong menu "Thêm" mở bằng bottom sheet. Biểu mẫu tạo và sửa mở toàn màn hình.
- Biểu mẫu tạo mở trong hộp thoại, gồm tên đăng nhập, vai trò và mật khẩu ban đầu tối thiểu 12 ký tự. Biểu mẫu sửa cho đổi vai trò. Các trường này cần khớp với API.
- Tài khoản của mình có nhãn "(Bạn)".
- Với Admin cuối cùng đang hoạt động, vô hiệu hóa "Khóa" và việc hạ vai trò, kèm lý do "Cần ít nhất một Admin đang hoạt động."
- **Nên có (AUTH-07):** thêm "Đặt lại mật khẩu". Sau khi xác nhận, hộp thoại hiện mật khẩu tạm một lần duy nhất kèm nút "Sao chép" và lời nhắc mật khẩu sẽ không hiển thị lại. Trên mobile, nội dung này hiện trong bottom sheet và chỉ đóng được bằng nút "Đã lưu mật khẩu" để tránh mất mật khẩu do chạm nhầm.

### 6.7. UI-10 Nhật ký thao tác

**Bắt buộc:** AUD-01 đến AUD-03. **Nên có:** AUD-04.

- **Desktop:** bộ lọc Người dùng, Hành động, Kết quả và Khoảng thời gian. Bảng gồm Thời gian, Người thực hiện, IP, Hành động, Đối tượng và Kết quả. Mới nhất ở trên, có phân trang.
- **Mobile:** nút "Bộ lọc (2)" mở bottom sheet, các điều kiện đang chọn hiện thành nhãn xóa được. Mỗi thẻ gồm hành động, kết quả, đối tượng, người thực hiện và thời gian. Phân trang dạng gọn.
- Mở rộng một dòng để xem chi tiết nếu có. Không có thao tác sửa hoặc xóa.
- Ghi chú "Nhật ký được lưu 90 ngày."
- **Nên có (AUD-04):** nút "Xuất CSV" ở đầu trang, xuất theo bộ lọc hiện tại và bị vô hiệu hóa khi không có kết quả.

### 6.8. UI-11 Tài khoản cá nhân

**Bắt buộc:** AUTH-02, AUTH-04. **Nên có:** UX-10.

- **Desktop:** một cột rộng tối đa 560 px. Khối thông tin gồm tên đăng nhập và vai trò. Khối "Đổi mật khẩu" gồm mật khẩu hiện tại, mật khẩu mới và nhập lại mật khẩu mới.
- **Mobile:** cùng nội dung, rộng toàn bộ.
- Gợi ý "Tối thiểu 12 ký tự" luôn hiển thị. Báo trước "Các phiên đăng nhập khác sẽ bị đăng xuất."
- Sai mật khẩu hiện tại báo ngay dưới ô đó. Thành công thì xóa trắng biểu mẫu.
- **Nên có (UX-10):** khối "Giao diện" với lựa chọn Tối / Sáng.

---

## 7. Trạng thái chung và câu chữ

| Tình huống | Cách xử lý |
| :---- | :---- |
| Tải lần đầu | Khung chờ |
| Làm mới nền | Giữ dữ liệu cũ, không nháy khung chờ |
| 401 | Về UI-01 với thông báo hết phiên |
| 403 | "Bạn không có quyền thực hiện thao tác này." |
| 404 | "Không tìm thấy đối tượng." kèm nút về danh sách |
| 409 khi điều khiển | "Đối tượng đang được xử lý bởi một thao tác khác." rồi tải lại trạng thái |
| 429 | "Quá nhiều yêu cầu. Vui lòng thử lại sau." |
| Agent lỗi hoặc quá thời gian | "Không nhận được phản hồi từ máy chủ." kèm "Thử lại". Với lệnh điều khiển, tải lại trạng thái trước khi cho gửi lại |
| 5xx | "Hệ thống gặp lỗi. Vui lòng thử lại." Không hiện stack trace |

- Dùng thống nhất: "Khởi động", "Dừng", "Khởi động lại", "Áp dụng", "Khôi phục", "Nhật ký thao tác", "Container".
- Thời gian theo múi giờ trình duyệt, dạng `02/01/2027 15:30`. Thời gian chạy dạng `3 ngày 4 giờ`.
- Thông báo thành công nêu đối tượng: "Đã khởi động lại `demo-web`."
- Mọi chức năng dùng được bằng bàn phím và có viền focus 2 px. Nút chỉ có biểu tượng phải có `aria-label`.

---

## 8. Dữ liệu mẫu

Dùng chung cho Figma và công cụ AI. Máy chủ: `vps-demo-01`. Người dùng: `admin01` (Admin), `operator01` (Operator), `viewer01` (Viewer).

| Dịch vụ | Mô tả | Trạng thái | Tự khởi động |
| :---- | :---- | :---- | :---- |
| `nginx-demo` | Trang web demo | Đang chạy | Bật |
| `report-worker` | Tạo báo cáo định kỳ | Lỗi | Bật |
| `cache-cleaner` | Dọn bộ nhớ đệm | Đã dừng | Tắt |

| Container | Image | Trạng thái | Thời gian chạy | Dự án |
| :---- | :---- | :---- | :---- | :---- |
| `demo-web` | `nginx:1.27-alpine` | Đang chạy | 3 ngày 4 giờ | `shop-demo` |
| `demo-api` | `node:22-alpine` | Đang chạy | 3 ngày 4 giờ | `shop-demo` |
| `demo-redis` | `redis:7-alpine` | Đang chạy | 12 giờ 20 phút | `shop-demo` |
| `load-test` | `polinux/stress` | Đã dừng | — | Không có |
| `ops-backend` | `ops/backend:1.0` | Đang chạy, Được bảo vệ | 5 ngày 2 giờ | `ops` |
| `ops-grafana` | `grafana/grafana-oss` | Đang chạy, Được bảo vệ | 5 ngày 2 giờ | `ops` |

Số liệu tổng quan tương ứng: 1 dịch vụ lỗi, 5 container đang chạy, 1 container đã dừng.

---

## 9. Quy trình với Figma và Google Stitch

1. Đưa `docs/DESIGN.md` vào Stitch và tạo màn hình bằng prompt ở mục 10. Bắt đầu với UI-07 ở cả hai khổ.
2. Đối chiếu kết quả với mục 1.2, mục 4 và mục 11. Công cụ AI hay tự thêm biểu đồ và tính năng thừa.
3. Xuất kết quả sau mỗi lượt làm việc và chuyển sang Figma.
4. Trong Figma, chia trang Nền tảng, Thành phần, Desktop, Mobile và Prototype. Lưu màu vào Variables theo tên ở mục 2.1. Gói Figma miễn phí có thể giới hạn số trang và số mode của Variables.
5. Chuẩn hóa thành phần theo UI kit Ant Design trên Figma Community, dùng Auto layout.
6. Nối prototype cho bốn luồng: đăng nhập; khởi động lại container trên mobile; sửa cấu hình sai, áp dụng bản đúng rồi khôi phục; góc nhìn Viewer.

Mã HTML/CSS do Stitch xuất chỉ dùng để tham khảo. Giao diện thật được viết bằng Ant Design.

---

## 10. Prompt mẫu cho Google Stitch

Prompt viết bằng tiếng Anh, chữ trên giao diện giữ tiếng Việt. Thêm câu sau vào đầu mỗi prompt:

```text
Follow the attached DESIGN.md. Dark theme, Ant Design style. All UI text in Vietnamese exactly as given. No charts, no metrics graphs, no terminal, no notification bell, no extra features.
```

**UI-01**

```text
Desktop 1440px login page. Centered 400px card, no sidebar. App name "Ops Console", title "Đăng nhập", fields "Tên đăng nhập" and "Mật khẩu" with show/hide icon, primary button "Đăng nhập", error alert "Tên đăng nhập hoặc mật khẩu không đúng, hoặc tài khoản tạm thời không thể đăng nhập.", hint "Liên hệ quản trị viên nếu bạn chưa có tài khoản." No sign up, no forgot password, no social login.
```

**UI-02**

```text
Desktop 1440px overview for admin01 (Admin) on host vps-demo-01. Title "Tổng quan". Three clickable stat cards: "Dịch vụ lỗi" 1 (red), "Container đang chạy" 5, "Container đã dừng" 1. Below, a 2/3 width list "Dịch vụ đang lỗi" with report-worker, "Tạo báo cáo định kỳ", 02/01/2027 14:05, and a 1/3 width card "Giám sát trên Grafana" about metrics, logs and alerts with button "Mở Grafana" and note "Cần đăng nhập riêng".
```

**UI-05**

```text
Desktop 1440px services list "Dịch vụ". Search and status filter. Table columns: Tên, Trạng thái, Tự khởi động, Đổi trạng thái lúc, Thao tác. Rows: nginx-demo "Trang web demo" running with "Khởi động lại" and "Dừng"; report-worker "Tạo báo cáo định kỳ" failed with "Khởi động"; cache-cleaner "Dọn bộ nhớ đệm" stopped with "Khởi động".
```

**UI-06**

```text
Desktop 1440px config editor "Cấu hình nginx-demo", breadcrumb "Dịch vụ / nginx-demo / Cấu hình", tag "Có thay đổi chưa áp dụng". Left 2/3: toolbar with "Hủy thay đổi", "Kiểm tra", primary "Áp dụng cấu hình"; Nginx code editor with line numbers, line 12 highlighted; error panel below "Dòng 12: thiếu dấu ;" and "File đang chạy không thay đổi." Right 1/3: "Lịch sử phiên bản" v5 "Hiện tại" by admin01 "Tăng giới hạn tải lên", v4, v3, v1 "Bản gốc".
```

Biến thể: thay phần lỗi bằng `a conflict warning "Cấu hình đã được thay đổi ở nơi khác." with "Sao chép bản của tôi" and "Tải lại bản mới nhất"`, `an auto-rollback error "Dịch vụ gặp lỗi với cấu hình mới. Hệ thống đã khôi phục phiên bản 5."` hoặc `a side-by-side diff of v4 and v5 with + and - markers`.

**UI-07 desktop**

```text
Desktop 1440px container list "Container". Search "Tìm theo tên container", status filter "Tất cả trạng thái". Table columns: Tên, Image, Trạng thái, Thời gian chạy, Thao tác. Running rows demo-web nginx:1.27-alpine, demo-api node:22-alpine, demo-redis redis:7-alpine with outlined "Khởi động lại" and "Dừng". Stopped row load-test polinux/stress with "Khởi động". Core rows ops-backend and ops-grafana with a lock tag "Được bảo vệ" instead of buttons. No checkboxes, no create or delete.
```

**UI-07 mobile**

```text
Mobile 360px container list "Container" with top app bar and hamburger menu. Search field and status filter. Vertical cards for demo-web, demo-api (running) each with two visible 44px buttons "Khởi động lại" and "Dừng"; load-test (stopped) with "Khởi động"; ops-backend with lock tag "Được bảo vệ" and no buttons. Second screen: confirmation bottom sheet with a drag handle over the dimmed list, "Khởi động lại container demo-web?", "Container sẽ gián đoạn trong lúc khởi động lại.", full-width stacked buttons with red "Khởi động lại" on top and "Hủy" at the bottom.
```

**UI-07 chi tiết**

```text
Desktop 1440px container detail "demo-web", tags "Đang chạy" and "Khỏe mạnh", buttons "Khởi động lại" and "Dừng". Info card: Image nginx:1.27-alpine, Cổng 8080:80, Chính sách khởi động lại unless-stopped, Thời điểm tạo 20/12/2026 09:15, Thời gian chạy 3 ngày 4 giờ. Side card with external links "Xem metric trên Grafana" and "Xem log trên Grafana". No environment variables, no logs panel.
```

**UI-07 Viewer**

```text
Desktop 1440px container list as viewer01 (Viewer), read-only. Sidebar only has Tổng quan, Dịch vụ, Container and "Mở Grafana". Same table without the actions column and without any control buttons.
```

**UI-09**

```text
Desktop 1440px users page "Người dùng" with primary button "Tạo người dùng". Table: Tên đăng nhập, Vai trò, Trạng thái, Thao tác. Rows admin01 (Bạn) Admin, operator01 Operator, viewer01 Viewer, all "Hoạt động", and operator02 "Đã khóa". Actions "Sửa", "Khóa" or "Mở khóa". No delete, no email, no avatars.
```

**UI-10**

```text
Desktop 1440px audit log "Nhật ký thao tác", note "Nhật ký được lưu 90 ngày", secondary button "Xuất CSV". Filters: Người dùng, Hành động, Kết quả, date range. Read-only table: Thời gian, Người thực hiện, IP, Hành động, Đối tượng, Kết quả with pagination. Sample results "Thành công", "Thất bại", "Bị từ chối". Use IPs like 203.0.113.10.
```

**UI-11**

```text
Desktop 1440px account page "Tài khoản cá nhân", single 560px column. Info card: operator01, Operator. Card "Đổi mật khẩu" with "Mật khẩu hiện tại", "Mật khẩu mới" hint "Tối thiểu 12 ký tự", "Nhập lại mật khẩu mới", note "Các phiên đăng nhập khác sẽ bị đăng xuất.", button "Đổi mật khẩu".
```

Để có bản mobile của màn hình khác, đổi khổ thành `Mobile 360px` và thêm `hamburger menu, single column, tables become cards, 44px touch targets, confirmations as bottom sheets, forms as full-screen panels`.

---

## 11. Danh sách kiểm tra

- [ ] Đủ 8 màn hình ở khổ 1440 px và 360 px.
- [ ] Không có nội dung thuộc mục 1.2.
- [ ] Mọi màn hình có dữ liệu đều có trạng thái tải, rỗng và lỗi.
- [ ] Mọi thao tác trong UX-05 có hộp xác nhận.
- [ ] Trạng thái luôn có chữ hoặc biểu tượng đi kèm màu.
- [ ] Có màn hình cho góc nhìn Operator và Viewer.
- [ ] Khởi động lại container từ Tổng quan trong tối đa 4 thao tác.
- [ ] Ở 360 px không cuộn ngang và vùng chạm đạt 44 x 44 px.
- [ ] Trên mobile, hộp xác nhận là bottom sheet, biểu mẫu và màn xem phiên bản mở toàn màn hình.
- [ ] Tính năng Nên có được đánh dấu riêng.

---

## 12. Điểm cần nhóm chốt

Các điểm dưới đây chưa được SRS quy định rõ. Tài liệu đang dùng phương án tạm.

| Vấn đề | Phương án tạm trong tài liệu |
| :---- | :---- |
| AUTH-03 khóa tài khoản sau 5 lần sai, trong khi AUTH-01 không cho lộ tài khoản có tồn tại | Dùng một thông báo chung cho cả sai mật khẩu và bị khóa |
| SVC-01 không yêu cầu tìm kiếm, lọc dịch vụ nhưng MON-05 cần liên kết tới dịch vụ lỗi | Có lọc theo trạng thái, tìm theo tên là đề xuất |
| Danh sách API chưa có endpoint cho AUTH-07 và AUD-04 | Cần bổ sung khi làm tính năng Nên có |
| CTR-05 chưa nói container ngoài allowlist có xuất hiện trong danh sách không | Chỉ vẽ container trong allowlist và container lõi |
| Chưa rõ container lõi có được tính vào số liệu tổng quan | Có tính |
| Chưa chốt tập giá trị trạng thái và kết quả audit | Dùng bảng ở mục 5.1 |
| Chưa rõ cách cấp mật khẩu ban đầu khi tạo người dùng và có đổi được tên đăng nhập không | Admin nhập mật khẩu ban đầu, chỉ sửa vai trò |
| Tự làm mới dữ liệu có thể khiến phiên không bao giờ hết hạn sau 30 phút | Cần thống nhất với backend cách tính hoạt động |
| SVC-06 chưa mô tả trường hợp tự hoàn tác cũng thất bại | Có thông báo lỗi riêng |
| Chưa có tên hiển thị chính thức của ứng dụng | Dùng tạm "Ops Console" |

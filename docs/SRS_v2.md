# Đặc tả yêu cầu phần mềm (SRS)

## Hệ thống Giám sát và Cấu hình Server

| Thông tin | Nội dung |
| :---- | :---- |
| Tên đề tài | Hệ thống Giám sát và Cấu hình Server |
| Tên repo | linux-ops-console |
| Phiên bản tài liệu | 1.1 |
| Ngày lập | 01/01/2027 |
| Quy mô nhóm | 3 thành viên |
| Công nghệ chính | React, Java (Spring Boot), Prometheus, Grafana, Loki, Docker |
| Hệ thống tham khảo | Portainer, Cockpit, Grafana |

## Mục lục

1. Giới thiệu
2. Người dùng và phân quyền
3. Yêu cầu chức năng
4. Yêu cầu giao diện
5. Yêu cầu phi chức năng
6. Kiến trúc, công nghệ và dữ liệu
7. Bảo mật và vận hành
8. Tổ chức nhóm
9. Đối chiếu tiêu chí chấm điểm
10. Rủi ro, kịch bản demo và hướng phát triển

---

## 1. Giới thiệu

### 1.1. Mục đích tài liệu

Tài liệu này xác định phạm vi, yêu cầu và tiêu chí nghiệm thu của Hệ thống Giám sát và Cấu hình Server. Nhóm dùng tài liệu để thống nhất công việc, chia nhiệm vụ, kiểm thử và làm nguồn nội dung cho báo cáo đồ án.

Phiên bản 1.1 tách hai giao diện: Grafana dùng để quan sát metric, log và cảnh báo; web React tự xây dùng để vận hành, cấu hình, phân quyền và audit.

### 1.2. Bối cảnh và mục tiêu

Việc theo dõi và vận hành một máy chủ Linux thường phải làm qua dòng lệnh và nhiều công cụ rời rạc. Người vận hành mất thời gian khi cần kiểm tra tài nguyên, tìm nguyên nhân lỗi trong log hoặc khởi động lại một dịch vụ, đặc biệt khi chỉ có điện thoại bên cạnh.

Hệ thống cung cấp hai giao diện web bổ sung cho nhau:

- **Grafana:** theo dõi CPU, RAM, ổ đĩa và mạng; tra cứu log; nhận cảnh báo khi tài nguyên vượt ngưỡng hoặc dịch vụ ngừng hoạt động.
- **Web vận hành (React):** điều khiển và cấu hình các dịch vụ được cho phép một cách an toàn; xem trạng thái và điều khiển container Docker; quản lý người dùng; lưu dấu vết mọi thao tác quản trị trên web này.

Người dùng đăng nhập riêng trên từng giao diện. Phiên bản hiện tại không làm đăng nhập một lần.

### 1.3. Phạm vi

Hệ thống quản lý **một máy chủ Linux** có cài Docker. Ứng dụng quản trị và các đối tượng được giám sát cùng chạy trên máy chủ này.

| Mã nhóm | Nhóm chức năng | Giao diện chính |
| :---- | :---- | :---- |
| AUTH | Xác thực và quản lý người dùng web vận hành | Web React |
| MON | Giám sát tài nguyên máy chủ | Grafana |
| LOG | Xem và tra cứu log | Grafana |
| SVC | Quản lý và cấu hình dịch vụ | Web React |
| CTR | Quản lý container | Web React |
| ALR | Cảnh báo và sự cố | Grafana |
| AUD | Nhật ký thao tác trên web vận hành | Web React |

Web vận hành không vẽ lại biểu đồ lịch sử, không làm trình xem log và không quản lý quy tắc cảnh báo. Các việc đó dùng Grafana, Prometheus, Loki và Grafana Alerting.

### 1.4. Ngoài phạm vi

- Quản lý nhiều máy chủ, cụm Kubernetes hoặc Docker Swarm.
- Terminal web hoặc bất kỳ hình thức chạy lệnh tùy ý nào.
- Quản lý tài khoản Linux, phân vùng ổ đĩa, mạng và tường lửa của máy chủ qua giao diện.
- Tạo, xóa container; build, pull image; quản lý volume và network của Docker.
- Tự đăng ký tài khoản công khai.
- Ứng dụng di động native. Web vận hành responsive đáp ứng nhu cầu trên điện thoại. Grafana dùng giao diện sẵn có của sản phẩm.
- Đăng nhập một lần giữa web vận hành và Grafana.
- Tự viết lại dashboard metric, trình xem log và bộ đánh giá cảnh báo trên React.
- Tính năng tích hợp AI trong giai đoạn hiện tại (xem mục 10.3).

### 1.5. Giả định và ràng buộc

- Nhóm có một VPS chạy Ubuntu Server LTS với quyền quản trị. Cấu hình khuyến nghị tối thiểu là 2 vCPU, 4 GB RAM và 40 GB ổ đĩa để chạy đồng thời toàn bộ thành phần.
- Nhóm có một tên miền hoặc tên miền con trỏ về VPS để cấp chứng chỉ HTTPS.
- Frontend viết bằng React, backend viết bằng Java.
- Mã nguồn lưu trên GitHub và công việc được theo dõi trên Trello.
- Các dịch vụ và container được phép điều khiển do quản trị viên máy chủ khai báo sẵn trong file cấu hình của Agent. Giao diện web không thay đổi được danh sách này.
- Dịch vụ dùng để trình diễn cấu hình phải tách biệt với reverse proxy và các thành phần lõi của ứng dụng quản trị.
- Grafana OSS được mở cho người dùng cuối qua HTTPS trên reverse proxy và bắt buộc đăng nhập. Tài khoản Grafana tách khỏi tài khoản web vận hành.
- Quyền trên Grafana OSS chỉ gần đúng với ba vai trò của web vận hành. Chi tiết ở mục 2.3.
- Các con số về hiệu năng, thời gian lưu và ngưỡng trong tài liệu là giá trị mục tiêu ban đầu. Nhóm điều chỉnh sau khi đo trên VPS thực tế.

### 1.6. Thuật ngữ

| Thuật ngữ | Giải thích |
| :---- | :---- |
| Metric | Chỉ số đo theo thời gian, ví dụ phần trăm CPU |
| Exporter | Thành phần xuất metric để Prometheus thu thập |
| systemd | Trình quản lý dịch vụ trên Linux |
| journald | Hệ thống ghi log của systemd |
| Agent | Tiến trình chạy trên máy chủ, thực hiện các thao tác được cho phép thay cho backend |
| Allowlist | Danh sách đối tượng hoặc thao tác được cho phép |
| Container lõi | Container thuộc chính ứng dụng quản trị, được bảo vệ khỏi thao tác điều khiển |
| Sự cố (incident) | Một lần quy tắc cảnh báo Grafana chuyển sang trạng thái Alerting cho đến khi trở về Normal |
| Audit log | Nhật ký ghi lại ai đã làm gì, khi nào và kết quả ra sao trên web vận hành |
| Web vận hành | Ứng dụng React + Spring Boot dùng để đăng nhập, điều khiển dịch vụ/container, cấu hình và xem audit |
| WAF | Tường lửa ứng dụng web |
| RBAC | Phân quyền theo vai trò |
| Folder Grafana | Thư mục chứa dashboard, dùng làm ranh giới quyền xem trên Grafana OSS |

### 1.7. Tham khảo Portainer, Cockpit và Grafana

| Hệ thống | Điểm tham khảo | Áp dụng trong đề tài |
| :---- | :---- | :---- |
| Portainer | Danh sách container kèm trạng thái và thao tác nhanh | Màn hình danh sách container trên web vận hành |
| Portainer | Trang chi tiết gồm thông tin, tài nguyên và log | Trang chi tiết container; metric và log mở trên Grafana |
| Portainer | Phân quyền người dùng | Ba vai trò cố định trên web vận hành |
| Cockpit | Trang tổng quan tài nguyên máy chủ | Dashboard Grafana |
| Cockpit | Xem log hệ thống và lọc theo mức độ | Dashboard log hoặc Explore trên Grafana |
| Cockpit | Bật, tắt và cấu hình tự khởi động dịch vụ | Màn hình dịch vụ trên web vận hành |
| Grafana | Dashboard, Explore, Alerting, contact point | Toàn bộ MON, LOG và ALR |

Điểm nhấn riêng của đề tài là kết hợp quan sát trên Grafana với vận hành an toàn trên web tiếng Việt: điều khiển dịch vụ và container theo allowlist, sửa cấu hình có kiểm tra, lưu phiên bản, khôi phục và audit log tập trung. Web vận hành dùng được trên điện thoại cho các thao tác restart và theo dõi trạng thái.

---

## 2. Người dùng và phân quyền

### 2.1. Vai trò trên web vận hành

| Vai trò | Mô tả |
| :---- | :---- |
| Admin | Quản trị toàn bộ web vận hành, người dùng, cấu hình dịch vụ và audit log |
| Operator | Vận hành hằng ngày: điều khiển dịch vụ, container và xem cấu hình |
| Viewer | Chỉ theo dõi danh sách và trạng thái dịch vụ, container |

Mỗi tài khoản web vận hành có đúng một vai trò. Quyền được kiểm tra ở backend cho mọi API. Việc ẩn nút trên giao diện chỉ để hỗ trợ trải nghiệm.

Quy tắc cảnh báo, kênh thông báo và dashboard không còn nằm trên web vận hành. Việc đó thuộc Grafana, theo mục 2.3.

### 2.2. Ma trận quyền web vận hành

| Chức năng | Admin | Operator | Viewer |
| :---- | :---: | :---: | :---: |
| Đăng nhập, đăng xuất, đổi mật khẩu của mình | Có | Có | Có |
| Quản lý người dùng | Có | Không | Không |
| Xem tổng quan trạng thái dịch vụ và container | Có | Có | Có |
| Xem danh sách, trạng thái dịch vụ và container | Có | Có | Có |
| Mở liên kết Grafana từ web vận hành | Có | Có | Có |
| Bật, tắt, khởi động lại dịch vụ | Có | Có | Không |
| Bật, tắt tự khởi động dịch vụ | Có | Không | Không |
| Xem nội dung và lịch sử cấu hình | Có | Có | Không |
| Sửa, áp dụng và khôi phục cấu hình | Có | Không | Không |
| Start, stop, restart container | Có | Có | Không |
| Xem và xuất audit log | Có | Không | Không |

Viewer không được xem nội dung cấu hình vì nguồn này có thể chứa thông tin nhạy cảm. Việc xem log thực hiện trên Grafana, không trên web vận hành.

### 2.3. Tài khoản và quyền trên Grafana

Grafana có hệ thống tài khoản riêng. Người dùng cuối mở Grafana tại đường dẫn công khai sau reverse proxy, ví dụ `https://<tên-miền>/grafana/`, và đăng nhập bằng tài khoản Grafana.

Nhóm tạo sẵn ba tài khoản mẫu, mật khẩu cấp lúc triển khai, không đưa vào Git:

| Tài khoản Grafana | Vai trò Grafana | Tương ứng gần đúng | Được xem |
| :---- | :---- | :---- | :---- |
| `grafana-admin` | Organization Admin | Admin | Toàn bộ dashboard, Explore, quy tắc cảnh báo, contact point, người dùng Grafana |
| `grafana-operator` | Editor | Operator | Dashboard metric, dashboard log, Explore, lịch sử cảnh báo; không quản lý user Grafana |
| `grafana-viewer` | Viewer | Viewer | Chỉ folder `metrics` và `alerts`. Không vào Explore. Không vào folder `logs` |

Cách ẩn log khỏi Viewer trên Grafana OSS:

- Folder `metrics` chứa dashboard CPU, RAM, ổ đĩa, mạng, container và uptime. Cả ba vai trò được xem.
- Folder `logs` chứa dashboard log hệ thống, dịch vụ và container. Chỉ Admin và Editor được xem. Viewer không được cấp quyền folder này.
- Folder `alerts` chứa dashboard trạng thái cảnh báo ở mức tổng quan, không nhúng nội dung log. Cả ba vai trò được xem.
- Folder `internal` chứa dashboard sức khỏe ứng dụng quản trị. Chỉ `grafana-admin` được xem.
- Không bật `viewers_can_edit`. Viewer mặc định không vào Explore.
- Không dựa vào Grafana để che secret trong log. Alloy che mật khẩu, token và header Authorization trước khi ghi vào Loki.

Giới hạn đã biết của Grafana OSS, nhóm phải nêu khi bảo vệ đồ án:

- Viewer vẫn query được data source nếu biết cách gọi API. Vì vậy log nhạy cảm không được đưa vào dashboard thuộc folder Viewer xem được.
- Quyền theo từng data source là tính năng Enterprise, không dùng trong đề tài.
- Vai trò Grafana không thay thế ma trận quyền ở mục 2.2.

### 2.4. Liên kết giữa hai giao diện

Web vận hành hiển thị nút mở Grafana. Người dùng tự đăng nhập Grafana nếu chưa có phiên. Từ trang chi tiết dịch vụ hoặc container, liên kết mở dashboard log hoặc metric đã lọc sẵn theo tên đối tượng, nếu người đó có quyền trên Grafana.

---

## 3. Yêu cầu chức năng

Mức ưu tiên:

- **Bắt buộc:** phải hoàn thành để sản phẩm được coi là đáp ứng đề bài.
- **Nên có:** làm sau khi nhóm Bắt buộc đã ổn định.
- **Có thể có:** chỉ làm khi còn thời gian.

### 3.1. Xác thực và quản lý người dùng (AUTH)

Các yêu cầu AUTH áp dụng cho web vận hành. Grafana dùng cơ chế đăng nhập riêng của Grafana, mật khẩu Admin Grafana cấp lúc triển khai và không nằm trong mã nguồn.

| Mã | Yêu cầu | Ưu tiên | Tiêu chí nghiệm thu |
| :---- | :---- | :---- | :---- |
| AUTH-01 | Đăng nhập bằng tên đăng nhập và mật khẩu | Bắt buộc | Đúng thông tin thì vào trang tổng quan. Sai thông tin thì nhận một thông báo chung, không tiết lộ tài khoản có tồn tại hay không |
| AUTH-02 | Đăng xuất và hết hạn phiên | Bắt buộc | Sau khi đăng xuất, phiên cũ bị từ chối. Phiên tự hết hạn sau 30 phút không hoạt động hoặc tối đa 8 giờ |
| AUTH-03 | Giới hạn đăng nhập sai | Bắt buộc | Sau 5 lần sai trong 15 phút, tài khoản bị tạm khóa đăng nhập 15 phút. Địa chỉ IP gửi quá nhiều yêu cầu nhận mã 429 |
| AUTH-04 | Đổi mật khẩu của chính mình | Bắt buộc | Phải nhập đúng mật khẩu hiện tại. Mật khẩu mới dài ít nhất 12 ký tự. Các phiên khác của tài khoản bị hủy |
| AUTH-05 | Admin tạo, sửa, khóa và mở khóa tài khoản | Bắt buộc | Tài khoản bị khóa mất phiên ngay và không đăng nhập được. Không thể khóa hoặc hạ quyền Admin cuối cùng đang hoạt động |
| AUTH-06 | Khởi tạo Admin đầu tiên | Bắt buộc | Admin đầu tiên được tạo lúc triển khai từ biến môi trường và phải đổi mật khẩu ở lần đăng nhập đầu. Mã nguồn không chứa mật khẩu mặc định |
| AUTH-07 | Admin đặt lại mật khẩu cho người dùng khác | Nên có | Hệ thống cấp mật khẩu tạm, hủy các phiên cũ và buộc đổi mật khẩu ở lần đăng nhập kế tiếp |
| AUTH-08 | Xác thực hai lớp bằng TOTP | Có thể có | Khi đã bật, đăng nhập chỉ thành công nếu mã TOTP hợp lệ |

### 3.2. Giám sát tài nguyên (MON)

MON thực hiện trên Grafana, lấy dữ liệu từ Prometheus. Web vận hành không vẽ biểu đồ lịch sử.

| Mã | Yêu cầu | Ưu tiên | Tiêu chí nghiệm thu |
| :---- | :---- | :---- | :---- |
| MON-01 | Hiển thị thông tin chung của máy chủ | Bắt buộc | Dashboard Grafana hiển thị tên máy, hệ điều hành, số nhân CPU, tổng RAM, dung lượng ổ đĩa và thời gian hoạt động |
| MON-02 | Hiển thị số liệu hiện tại của CPU, RAM, ổ đĩa và mạng | Bắt buộc | Có phần trăm CPU, load average, RAM đã dùng, dung lượng từng phân vùng và tốc độ gửi/nhận. Tỷ lệ RAM và ổ đĩa lệch không quá 5 điểm phần trăm so với công cụ trên máy chủ tại cùng thời điểm |
| MON-03 | Tự động cập nhật số liệu | Bắt buộc | Dashboard Grafana tự làm mới theo chu kỳ scrape 15 giây. Người dùng tạm dừng và tiếp tục được trên Grafana |
| MON-04 | Xem biểu đồ lịch sử | Bắt buộc | Chọn được 1 giờ, 6 giờ, 24 giờ và 7 ngày. Khoảng mất dữ liệu hiển thị thành khoảng trống |
| MON-05 | Tổng hợp tình trạng vận hành | Bắt buộc | Web vận hành cho biết số dịch vụ lỗi và số container đang chạy/đã dừng, kèm liên kết tới màn hình tương ứng. Số cảnh báo đang mở xem trên Grafana |
| MON-06 | Báo trạng thái mất dữ liệu | Bắt buộc | Khi Prometheus hoặc exporter ngừng hoạt động, dashboard Grafana hiển thị panel trống hoặc trạng thái không có dữ liệu |
| MON-07 | Chọn khoảng thời gian tùy ý và xem tốc độ đọc/ghi ổ đĩa | Nên có | Người dùng chọn được khoảng thời gian trên Grafana và xem được tốc độ đọc/ghi |
| MON-08 | Xuất số liệu | Có thể có | Grafana xuất được dữ liệu panel đang xem |

### 3.3. Log (LOG)

Nguồn log gồm journald của hệ thống, log của các dịch vụ trong allowlist và log của container. Log được Alloy thu thập, Loki lưu, Grafana hiển thị. Log của container lõi chỉ tài khoản Grafana Admin được xem, bằng dashboard riêng trong folder `internal` hoặc `logs` hạn chế.

| Mã | Yêu cầu | Ưu tiên | Tiêu chí nghiệm thu |
| :---- | :---- | :---- | :---- |
| LOG-01 | Xem log theo nguồn | Bắt buộc | Mỗi dòng có thời gian, nguồn, mức độ và nội dung. Từ trang chi tiết dịch vụ hoặc container trên web vận hành mở được liên kết Grafana đã lọc sẵn |
| LOG-02 | Lọc theo thời gian, nguồn và mức độ | Bắt buộc | Kết quả chỉ chứa các dòng thỏa điều kiện lọc trên Grafana hoặc LogQL đã lưu trong dashboard |
| LOG-03 | Tìm kiếm theo từ khóa | Bắt buộc | Tìm được chuỗi con trong nội dung log trên Grafana |
| LOG-04 | Theo dõi log trực tiếp | Bắt buộc | Dòng log mới xuất hiện trên Grafana trong vòng 10 giây. Có cách tạm dừng trên giao diện Grafana |
| LOG-05 | Giới hạn kết quả | Bắt buộc | Dashboard hoặc Explore giới hạn số dòng mỗi lần xem. Truy vấn mặc định không vượt quá 24 giờ |
| LOG-06 | Che thông tin nhạy cảm | Bắt buộc | Alloy che các mẫu phổ biến như mật khẩu, token và header Authorization trước khi ghi Loki |
| LOG-07 | Tải log đang lọc về máy | Nên có | Grafana hoặc Explore xuất được log đang xem |
| LOG-08 | Biểu đồ số lượng log theo mức độ | Có thể có | Dashboard Grafana có panel đếm log theo mức độ |

Viewer Grafana không vào folder `logs` và không vào Explore.

### 3.4. Quản lý và cấu hình dịch vụ (SVC)

Đối tượng là các dịch vụ systemd nằm trong allowlist của Agent. Mỗi dịch vụ khai báo thao tác được phép, đường dẫn file cấu hình, lệnh kiểm tra cú pháp và tập chỉ thị được chấp nhận. Dịch vụ mẫu là một tiến trình Nginx riêng chạy bằng tài khoản không có đặc quyền, phục vụ một trang web demo.

Đây là phần lõi của web vận hành. Grafana không thay thế các yêu cầu dưới đây.

| Mã | Yêu cầu | Ưu tiên | Tiêu chí nghiệm thu |
| :---- | :---- | :---- | :---- |
| SVC-01 | Liệt kê dịch vụ được quản lý | Bắt buộc | Hiển thị tên, mô tả, trạng thái chạy, trạng thái tự khởi động và thời điểm đổi trạng thái gần nhất |
| SVC-02 | Bật, tắt và khởi động lại dịch vụ | Bắt buộc | Sau khi thao tác thành công, trạng thái trên giao diện khớp với `systemctl`. Thao tác thất bại trả về lý do |
| SVC-03 | Bật, tắt tự khởi động cùng hệ thống | Bắt buộc | Trạng thái enabled/disabled thay đổi đúng trên máy chủ |
| SVC-04 | Xem và sửa file cấu hình | Bắt buộc | Trình soạn thảo hiển thị nội dung hiện tại. File được xác định theo dịch vụ, người dùng không truyền được đường dẫn tùy ý |
| SVC-05 | Kiểm tra cấu hình trước khi áp dụng | Bắt buộc | Cấu hình sai cú pháp hoặc chứa chỉ thị ngoài danh sách cho phép bị từ chối kèm thông báo lỗi. File đang chạy giữ nguyên |
| SVC-06 | Áp dụng cấu hình và tự hoàn tác khi lỗi | Bắt buộc | Sau khi ghi file, hệ thống nạp lại dịch vụ và kiểm tra trạng thái. Nếu dịch vụ lỗi, hệ thống khôi phục bản trước đó và báo cho người dùng |
| SVC-07 | Lưu lịch sử phiên bản cấu hình | Bắt buộc | Mỗi lần áp dụng thành công tạo một phiên bản gồm nội dung, người sửa, thời gian và ghi chú. Bản gốc được lưu khi bắt đầu quản lý |
| SVC-08 | Khôi phục phiên bản cũ | Bắt buộc | Bản khôi phục đi qua cùng quy trình kiểm tra và được ghi thành một phiên bản mới |
| SVC-09 | Chống ghi đè đồng thời | Bắt buộc | Nếu file đã thay đổi kể từ lúc người dùng mở, yêu cầu lưu bị từ chối với mã 409 và người dùng được yêu cầu tải lại |
| SVC-10 | So sánh khác biệt giữa hai phiên bản | Nên có | Giao diện đánh dấu các dòng thêm, xóa, sửa |
| SVC-11 | Sửa một số tham số bằng biểu mẫu | Có thể có | Tham số như cổng hoặc giới hạn dung lượng tải lên có kiểm tra miền giá trị |

Luồng áp dụng cấu hình:

```mermaid
flowchart TD
    A[Admin gửi cấu hình] --> B{Phiên bản còn mới nhất?}
    B -->|Không| C[Trả lỗi xung đột]
    B -->|Có| D{Chỉ thị và cú pháp hợp lệ?}
    D -->|Không| E[Trả lỗi kiểm tra]
    D -->|Có| F[Sao lưu và ghi file]
    F --> G[Nạp lại dịch vụ]
    G --> H{Dịch vụ hoạt động?}
    H -->|Có| I[Lưu phiên bản mới]
    H -->|Không| J[Khôi phục bản trước]
    I --> K[Ghi audit log]
    J --> K
    E --> K
```

### 3.5. Quản lý container (CTR)

| Mã | Yêu cầu | Ưu tiên | Tiêu chí nghiệm thu |
| :---- | :---- | :---- | :---- |
| CTR-01 | Liệt kê, tìm kiếm và lọc container | Bắt buộc | Hiển thị tên, image, trạng thái, thời gian chạy. Tìm theo tên và lọc theo trạng thái |
| CTR-02 | Xem chi tiết container | Bắt buộc | Hiển thị image, cổng, chính sách khởi động lại, thời điểm tạo và trạng thái healthcheck nếu có. API không trả về biến môi trường |
| CTR-03 | Xem CPU và RAM của từng container | Bắt buộc | Trang chi tiết có liên kết mở dashboard Grafana của container đó. Biểu đồ lịch sử nằm trên Grafana, lấy từ cAdvisor |
| CTR-04 | Start, stop và restart container | Bắt buộc | Trạng thái sau thao tác khớp với `docker ps`. Chỉ thao tác phù hợp với trạng thái hiện tại được chấp nhận |
| CTR-05 | Bảo vệ container lõi và container ngoài allowlist | Bắt buộc | Gọi trực tiếp API điều khiển các container này bị từ chối với mã 403 và được ghi audit log |
| CTR-06 | Chống thao tác chồng chéo | Bắt buộc | Khi một container đang được xử lý, yêu cầu thứ hai trên cùng container nhận mã 409. Quy tắc này áp dụng tương tự cho dịch vụ |
| CTR-07 | Nhóm container theo dự án Docker Compose | Nên có | Danh sách nhóm được theo nhãn dự án Compose |
| CTR-08 | Thao tác trên nhiều container cùng lúc | Có thể có | Kết quả được báo riêng cho từng container |

### 3.6. Cảnh báo và sự cố (ALR)

ALR thực hiện bằng Grafana Alerting, Prometheus, Blackbox Exporter và metric trạng thái dịch vụ/container. Backend Spring Boot không đánh giá cảnh báo và không gửi Telegram hay email.

Để Grafana biết dịch vụ hoặc container ngừng chạy, nhóm xuất metric trạng thái vào Prometheus, ví dụ bằng exporter systemd và cAdvisor hoặc metric do Agent công bố nội bộ. Grafana chỉ đọc các metric này.

| Mã | Yêu cầu | Ưu tiên | Tiêu chí nghiệm thu |
| :---- | :---- | :---- | :---- |
| ALR-01 | Quản lý quy tắc cảnh báo theo ngưỡng metric | Bắt buộc | Trên Grafana, Admin tạo, sửa, bật/tắt quy tắc gồm chỉ số, ngưỡng, thời gian duy trì và mức độ. Có sẵn quy tắc mẫu cho CPU, RAM và ổ đĩa, cấp bằng file provisioning |
| ALR-02 | Kiểm tra uptime của endpoint HTTP | Bắt buộc | Blackbox Exporter kiểm tra định kỳ. Grafana hiển thị trạng thái, thời gian phản hồi. Đích kiểm tra chỉ thuộc danh sách host khai báo trong cấu hình triển khai |
| ALR-03 | Cảnh báo khi dịch vụ hoặc container được theo dõi ngừng chạy | Bắt buộc | Dừng một đối tượng đang được theo dõi từ bên ngoài hệ thống sẽ làm quy tắc Grafana chuyển sang Alerting |
| ALR-04 | Vòng đời sự cố | Bắt buộc | Cảnh báo đi qua Pending, Alerting/Firing và Normal/Resolved. Grafana không tạo nhiều cảnh báo mở trùng cho cùng một quy tắc và đối tượng |
| ALR-05 | Gửi thông báo qua Telegram hoặc email | Bắt buộc | Có ít nhất một contact point hoạt động, gửi khi cảnh báo firing và khi resolved. Có chức năng gửi thử trên Grafana |
| ALR-06 | Xem lịch sử sự cố | Bắt buộc | Grafana hiển thị lịch sử alert, lọc được theo trạng thái và thời gian |
| ALR-07 | Xác nhận đã tiếp nhận sự cố | Nên có | Dùng silence hoặc ghi chú trên Grafana khi quy trình nhóm chọn cách đó |
| ALR-08 | Tạm tắt thông báo trong một khoảng thời gian | Nên có | Tạo silence trên Grafana trong thời gian bảo trì. Cảnh báo vẫn được ghi nhận nhưng không gửi thông báo |
| ALR-09 | Cảnh báo theo số dòng log lỗi | Có thể có | Quy tắc Grafana dựa trên Loki khi số dòng lỗi vượt ngưỡng |

### 3.7. Nhật ký thao tác (AUD)

Audit log ghi thao tác trên web vận hành. Thao tác cấu hình dashboard hoặc alert trên Grafana không đi vào bảng `audit_logs` của ứng dụng; nhóm dùng lịch sử thay đổi trên Grafana nếu có, hoặc ghi nhận trong báo cáo vận hành.

| Mã | Yêu cầu | Ưu tiên | Tiêu chí nghiệm thu |
| :---- | :---- | :---- | :---- |
| AUD-01 | Ghi lại thao tác quan trọng | Bắt buộc | Ghi đăng nhập, đăng xuất, thay đổi người dùng, điều khiển dịch vụ và container, thay đổi cấu hình và các lần bị từ chối quyền. Mỗi bản ghi có người thực hiện, IP, hành động, đối tượng, thời gian và kết quả |
| AUD-02 | Tra cứu audit log | Bắt buộc | Lọc theo người dùng, hành động, kết quả và thời gian, có phân trang |
| AUD-03 | Bảo vệ audit log | Bắt buộc | Không có API sửa hoặc xóa bản ghi. Nội dung không chứa mật khẩu, token hay secret |
| AUD-04 | Xuất audit log ra CSV | Nên có | File khớp bộ lọc đang chọn và các ô được xử lý để tránh chèn công thức bảng tính |

---

## 4. Yêu cầu giao diện

### 4.1. Danh sách màn hình web vận hành

| Mã | Màn hình | Nội dung chính | Yêu cầu liên quan |
| :---- | :---- | :---- | :---- |
| UI-01 | Đăng nhập | Biểu mẫu đăng nhập, thông báo lỗi | AUTH-01, AUTH-03 |
| UI-02 | Tổng quan | Tên máy, số dịch vụ lỗi, số container đang chạy/đã dừng, liên kết mở Grafana | MON-05, SVC-01, CTR-01 |
| UI-05 | Dịch vụ | Danh sách và trang chi tiết dịch vụ, liên kết log/metric trên Grafana | SVC-01 đến SVC-03, LOG-01, MON-02 |
| UI-06 | Cấu hình dịch vụ | Trình soạn thảo, kết quả kiểm tra, lịch sử phiên bản | SVC-04 đến SVC-09 |
| UI-07 | Container | Danh sách và trang chi tiết container, liên kết metric/log trên Grafana | CTR-01 đến CTR-06 |
| UI-09 | Người dùng | Danh sách và biểu mẫu tài khoản | AUTH-05 |
| UI-10 | Audit log | Bộ lọc và bảng nhật ký | AUD-02 |
| UI-11 | Tài khoản cá nhân | Thông tin và đổi mật khẩu | AUTH-04 |

UI-03 (Giám sát), UI-04 (Log) và UI-08 (Cảnh báo) không còn là màn hình React. Người dùng mở các dashboard Grafana tương ứng.

### 4.2. Màn hình Grafana

| Mã | Dashboard / khu vực | Nội dung chính | Yêu cầu liên quan |
| :---- | :---- | :---- | :---- |
| GF-01 | Tổng quan máy chủ | Thông tin host, CPU, RAM, ổ đĩa, mạng | MON-01 đến MON-04, MON-06 |
| GF-02 | Container | CPU và RAM từng container | CTR-03 |
| GF-03 | Log | Log hệ thống, dịch vụ, container | LOG-01 đến LOG-06 |
| GF-04 | Cảnh báo và uptime | Trạng thái alert, lịch sử, kết quả Blackbox | ALR-01 đến ALR-06 |
| GF-05 | Nội bộ | Sức khỏe backend, proxy, chứng chỉ | OPS-06 đến OPS-10 |

Các dashboard được cấp sẵn bằng file provisioning trong repo.

### 4.3. Yêu cầu chung của web vận hành

| Mã | Yêu cầu | Tiêu chí nghiệm thu |
| :---- | :---- | :---- |
| UX-01 | Giao diện thống nhất | Dùng chung bảng màu, kiểu chữ, khoảng cách và bộ thành phần. Ngôn ngữ giao diện web vận hành là tiếng Việt |
| UX-02 | Bố cục trên desktop (từ 1024 px) | Thanh điều hướng bên trái, nội dung nhiều cột |
| UX-03 | Bố cục trên mobile (từ 360 px) | Điều hướng thu gọn thành menu, bảng chuyển thành thẻ hoặc chỉ giữ cột chính, trang không cuộn ngang. Vùng chạm tối thiểu 44 x 44 px |
| UX-04 | Trạng thái tải, rỗng và lỗi | Mọi màn hình có dữ liệu đều có khung chờ, thông báo khi không có dữ liệu và thông báo lỗi kèm nút thử lại |
| UX-05 | Xác nhận thao tác nguy hiểm | Stop, restart, áp dụng hoặc khôi phục cấu hình và khóa tài khoản đều có hộp xác nhận nêu rõ đối tượng và hậu quả |
| UX-06 | Phản hồi thao tác | Nút bị khóa trong lúc xử lý. Kết quả thành công hoặc thất bại được thông báo |
| UX-07 | Trạng thái dễ nhận biết | Trạng thái thể hiện bằng cả màu và chữ hoặc biểu tượng |
| UX-08 | Cảnh báo rời trang | Khi cấu hình chưa lưu, rời trang sẽ có hỏi xác nhận |
| UX-09 | Giữ bộ lọc trên URL | Tải lại trang hoặc chia sẻ liên kết vẫn giữ bộ lọc |
| UX-10 | Chế độ sáng/tối (Nên có) | Lựa chọn được ghi nhớ trên trình duyệt |

Trên mobile, web vận hành phải restart container và xem trạng thái dịch vụ thuận tiện. Việc xem biểu đồ sâu và log thực hiện trên Grafana. Việc sửa cấu hình dài được ưu tiên cho desktop. Grafana giữ giao diện gốc, không bắt buộc Việt hóa.

---

## 5. Yêu cầu phi chức năng

| Mã | Nhóm | Yêu cầu | Cách kiểm tra |
| :---- | :---- | :---- | :---- |
| NFR-01 | Hiệu năng | 95% yêu cầu đọc dữ liệu từ cơ sở dữ liệu phản hồi dưới 500 ms với 10 người dùng đồng thời | Kiểm thử tải |
| NFR-02 | Hiệu năng | Dashboard Grafana truy vấn metric 24 giờ và log 1 giờ hiển thị dưới 3 giây trên VPS của nhóm | Đo thời gian trên Grafana |
| NFR-03 | Hiệu năng | Trang tổng quan web vận hành hiển thị nội dung chính dưới 3 giây trên kết nối băng rộng thông thường | Công cụ đo của trình duyệt |
| NFR-04 | Độ trễ dữ liệu | Chu kỳ thu thập metric là 15 giây. Grafana Alerting đánh giá theo chu kỳ cấu hình, mục tiêu 30 giây | Kiểm tra cấu hình |
| NFR-05 | Lưu trữ | Metric lưu 15 ngày, log lưu 7 ngày, audit log lưu 90 ngày. Lịch sử alert giữ theo cấu hình Grafana, mục tiêu 90 ngày | Kiểm tra cấu hình và tác vụ dọn dẹp |
| NFR-06 | Độ tin cậy | Các thành phần tự khởi động lại sau sự cố hoặc khi máy chủ khởi động lại | Khởi động lại VPS |
| NFR-07 | Độ tin cậy | Khi Grafana, Prometheus hoặc Loki lỗi, web vận hành vẫn điều khiển được dịch vụ và container. Lời gọi tới Agent có thời gian chờ | Tắt thử từng thành phần |
| NFR-08 | Sao lưu | PostgreSQL được sao lưu hằng ngày, giữ 7 bản và có ít nhất một bản ngoài VPS | Thử khôi phục một lần |
| NFR-09 | Tài nguyên | Mỗi container của hệ thống có giới hạn bộ nhớ và xoay vòng log | Kiểm tra file Compose |
| NFR-10 | Khả năng sử dụng | Người dùng tìm và restart được một container trong tối đa 4 thao tác từ trang tổng quan | Chạy thử kịch bản |
| NFR-11 | Tương thích | Web vận hành hoạt động trên hai phiên bản gần nhất của Chrome, Firefox, Edge và Safari trên iOS | Kiểm thử thủ công |
| NFR-12 | Bảo trì | Có kiểm thử tự động cho phân quyền và luồng áp dụng cấu hình. API có tài liệu OpenAPI. Dashboard và alert Grafana có file provisioning trong repo | Kết quả CI và file cấu hình |
| NFR-13 | Thời gian | Dữ liệu lưu theo UTC và hiển thị theo múi giờ của trình duyệt | Kiểm thử |

---

## 6. Kiến trúc, công nghệ và dữ liệu

### 6.1. Kiến trúc tổng thể

```mermaid
flowchart LR
    User[Trình duyệt] -->|HTTPS| Proxy["Nginx + WAF"]
    Proxy --> FE[Frontend React]
    Proxy -->|"/api"| BE[Backend Spring Boot]
    Proxy -->|"/grafana"| Grafana[Grafana]
    BE --> DB[(PostgreSQL)]
    BE --> Agent[Agent trên máy chủ]
    Agent --> Docker[Docker Engine]
    Agent --> Services[Dịch vụ systemd]
    Grafana --> Prom[Prometheus]
    Grafana --> Loki[Loki]
    Prom --> NodeExp[Node Exporter]
    Prom --> Cadv[cAdvisor]
    Prom --> Blackbox[Blackbox Exporter]
    Alloy[Grafana Alloy] --> Loki
    Journald[journald] --> Alloy
    Docker --> Alloy
    Grafana --> Notify[Telegram hoặc email]
```

Phân chia trách nhiệm:

- **Frontend React** là giao diện vận hành: đăng nhập, tổng quan trạng thái, dịch vụ, cấu hình, container, người dùng, audit.
- **Backend Spring Boot** xử lý xác thực, phân quyền, nghiệp vụ vận hành và audit. Backend không truy vấn PromQL hay LogQL cho người dùng cuối và không đánh giá cảnh báo.
- **Prometheus** thu thập và lưu metric. **Loki** lưu log do Grafana Alloy thu thập.
- **Grafana** là giao diện quan sát cho người dùng cuối và cũng dùng để theo dõi sức khỏe của chính ứng dụng quản trị (mục 7.5).
- **Agent** là thành phần duy nhất của ứng dụng được điều khiển Docker và systemd.
- **Grafana Alerting** gửi thông báo Telegram hoặc email.

### 6.2. Agent giới hạn quyền

- Agent chạy trực tiếp trên máy chủ dưới dạng dịch vụ systemd, bằng một tài khoản riêng.
- Agent chỉ nhận kết nối từ backend qua kênh nội bộ (Unix socket hoặc địa chỉ nội bộ) và yêu cầu xác thực bằng khóa bí mật.
- API của Agent chỉ gồm các thao tác cố định: liệt kê, xem, start, stop, restart, enable, disable, đọc, kiểm tra và ghi cấu hình.
- Allowlist nằm trong file thuộc sở hữu root. Agent tự kiểm tra allowlist độc lập với backend.
- Quyền điều khiển systemd được cấp qua quy tắc polkit, giới hạn đúng các dịch vụ trong allowlist. Các dịch vụ như `ssh`, `docker` và chính Agent không nằm trong danh sách.
- Quyền truy cập trực tiếp Docker socket tương đương quyền root. Vì vậy Agent truy cập Docker qua một proxy lọc, chỉ mở các endpoint cần cho việc xem và điều khiển. Backend không được gắn Docker socket. Grafana Alloy và cAdvisor cũng chỉ được cấp quyền truy cập Docker ở mức tối thiểu mà công cụ hỗ trợ.
- Lệnh hệ thống được gọi với tham số cố định, không ghép chuỗi qua shell.
- Phần cấu hình được sửa là một file con có phạm vi hẹp. Agent chỉ chấp nhận các chỉ thị và miền giá trị đã khai báo, từ chối chỉ thị nạp module, nạp file khác hoặc trỏ ra ngoài thư mục cho phép. Dịch vụ được cấu hình chạy bằng tài khoản không có đặc quyền.

### 6.3. Công nghệ đề xuất

Nhóm chọn phiên bản ổn định còn được hỗ trợ tại thời điểm bắt đầu và cố định phiên bản trong dự án.

| Thành phần | Công nghệ | Lý do chọn |
| :---- | :---- | :---- |
| Frontend | React, TypeScript, Vite | Đúng yêu cầu đề tài, hệ sinh thái lớn |
| Giao diện | Một thư viện thành phần như Mantine hoặc Ant Design | Có sẵn bố cục responsive và thành phần thống nhất |
| Soạn thảo cấu hình | CodeMirror | Soạn thảo file cấu hình trên web vận hành |
| Gọi API | TanStack Query | Tự làm mới, lưu đệm và xử lý trạng thái tải/lỗi |
| Backend | Java LTS, Spring Boot, Spring Security | Hệ sinh thái bảo mật, tác vụ định kỳ và giám sát đầy đủ |
| Truy cập dữ liệu | Spring Data JPA, Flyway | Quản lý thay đổi lược đồ có phiên bản |
| Cơ sở dữ liệu | PostgreSQL | Lưu dữ liệu quan hệ và giao dịch tin cậy |
| Metric | Prometheus, Node Exporter, cAdvisor, Blackbox Exporter | Bộ công cụ tiêu chuẩn cho máy chủ, container và uptime |
| Log | Grafana Loki, Grafana Alloy | Tích hợp sẵn với Grafana |
| Quan sát và cảnh báo | Grafana OSS, Grafana Alerting | Có sẵn dashboard, Explore, alert rule và contact point |
| Giám sát nội bộ | Grafana, Spring Boot Actuator, Micrometer | Theo dõi JVM, API và hạ tầng của ứng dụng |
| Agent | Java (Spring Boot) hoặc một tiến trình gọn khác do nhóm chọn | Dùng Java giúp nhóm giữ một ngôn ngữ phía server |
| Triển khai | Docker Compose, Nginx, ModSecurity với OWASP CRS | Đóng gói đồng nhất và có WAF mã nguồn mở |
| CI/CD | GitHub Actions, GitHub Container Registry | Tích hợp sẵn với GitHub |

Danh sách đích kiểm tra uptime nằm trong file cấu hình triển khai của Prometheus/Blackbox. Đổi danh sách này là thay đổi cấu hình hạ tầng, không làm trên web vận hành.

### 6.4. Mô hình dữ liệu

Metric lưu trong Prometheus và log lưu trong Loki. Quy tắc cảnh báo, silence và contact point lưu trong Grafana. PostgreSQL chỉ lưu dữ liệu web vận hành.

| Bảng | Trường chính | Ghi chú |
| :---- | :---- | :---- |
| `users` | id, username, password_hash, role, status, must_change_password, failed_attempts, first_failed_at, locked_until | Tài khoản và vai trò web vận hành |
| `sessions` | id, user_id, created_at, last_seen_at, expires_at | Có thể dùng Spring Session JDBC |
| `config_versions` | id, service_name, version, content, checksum, note, restored_from, created_by, created_at | Duy nhất theo (service_name, version) |
| `audit_logs` | id, user_id, username, ip, action, target_type, target_id, result, detail, created_at | Chỉ thêm mới |

```mermaid
erDiagram
    users ||--o{ sessions : has
    users ||--o{ config_versions : creates
    users ||--o{ audit_logs : performs
```

### 6.5. Nhóm API

API dùng tiền tố `/api/v1`, dữ liệu JSON và định dạng lỗi thống nhất. Quyền truy cập theo ma trận ở mục 2.2.

| Nhóm | Endpoint chính |
| :---- | :---- |
| Xác thực | `POST /auth/login`, `POST /auth/logout`, `GET /auth/me`, `POST /auth/change-password` |
| Người dùng | `GET, POST /users`, `PATCH /users/{id}` |
| Tổng quan | `GET /host`, `GET /dashboard/summary` |
| Dịch vụ | `GET /services`, `GET /services/{name}`, `POST /services/{name}/actions` |
| Cấu hình | `GET, PUT /services/{name}/config`, `POST /services/{name}/config/validate`, `GET /services/{name}/config/versions`, `POST /services/{name}/config/versions/{version}/restore` |
| Container | `GET /containers`, `GET /containers/{name}`, `POST /containers/{name}/actions` |
| Audit | `GET /audit-logs` |

`GET /host` trả về thông tin nhận diện máy chủ để trang tổng quan hiển thị, không trả chuỗi metric lịch sử. `GET /dashboard/summary` trả về số dịch vụ lỗi và số container theo trạng thái.

Backend không còn các nhóm API `/metrics`, `/logs`, `/alert-rules`, `/uptime-checks`, `/incidents`, `/notification-channels`.

Container được định danh theo tên để allowlist và lịch sử vẫn đúng khi container được tạo lại. Yêu cầu lưu cấu hình gửi kèm checksum của bản đã đọc để phát hiện xung đột.

---

## 7. Bảo mật và vận hành

### 7.1. Bảo mật ứng dụng

| Mã | Yêu cầu |
| :---- | :---- |
| SEC-01 | Mật khẩu web vận hành được băm bằng BCrypt hoặc Argon2 |
| SEC-02 | Phiên đăng nhập dùng cookie `HttpOnly`, `Secure`, `SameSite` và có chống CSRF cho yêu cầu thay đổi dữ liệu |
| SEC-03 | Mọi API kiểm tra quyền ở backend và mặc định từ chối |
| SEC-04 | Kiểm tra dữ liệu đầu vào. Truy vấn cơ sở dữ liệu dùng tham số. Người dùng không gửi PromQL hoặc LogQL qua API của web vận hành |
| SEC-05 | Nội dung cấu hình luôn hiển thị dạng văn bản. Có Content Security Policy và các header bảo mật trên web vận hành |
| SEC-06 | Đích kiểm tra uptime bị giới hạn theo danh sách host trong file cấu hình để ngăn truy cập tùy ý vào mạng nội bộ |
| SEC-07 | Thông báo lỗi trả về người dùng không chứa stack trace hay chi tiết nội bộ |
| SEC-25 | Grafana bắt buộc đăng nhập. Anonymous access bị tắt. Đăng ký tài khoản Grafana công khai bị tắt |

### 7.2. Rà quét và khắc phục lỗ hổng

| Mã | Hạng mục | Công cụ gợi ý | Thời điểm |
| :---- | :---- | :---- | :---- |
| SEC-08 | Lỗ hổng thư viện phụ thuộc | Dependabot, OWASP Dependency-Check, `npm audit` | Mỗi pull request và định kỳ |
| SEC-09 | Phân tích mã nguồn tĩnh | CodeQL hoặc SonarQube Cloud | Mỗi pull request |
| SEC-10 | Quét image container | Trivy | Mỗi lần build image |
| SEC-11 | Phát hiện secret trong mã nguồn | Gitleaks | Mỗi pull request |
| SEC-12 | Quét động ứng dụng đang chạy | ZAP baseline scan trên chính hệ thống của nhóm, gồm web vận hành và trang đăng nhập Grafana | Trước mỗi đợt phát hành chính |
| SEC-13 | Đánh giá cấu hình máy chủ | Lynis | Trước và sau khi hardening |

Quy trình xử lý:

1. Ghi nhận từng phát hiện vào sổ theo dõi gồm mã, mức độ, thành phần, người phụ trách và trạng thái.
2. Lỗ hổng mức Nghiêm trọng và Cao đã có bản vá phải được sửa trước khi phát hành. CI chặn các trường hợp này.
3. Trường hợp chấp nhận rủi ro hoặc cảnh báo nhầm phải ghi lý do.
4. Quét lại sau khi sửa và lưu kết quả trước/sau làm minh chứng.

Việc quét chỉ thực hiện trên hệ thống do nhóm sở hữu.

### 7.3. Tường lửa, WAF và hardening máy chủ

| Mã | Yêu cầu |
| :---- | :---- |
| SEC-14 | Tường lửa mặc định chặn kết nối đến. Chỉ mở 80, 443 và cổng SSH. SSH giới hạn theo IP khi khả thi |
| SEC-15 | Chỉ reverse proxy công khai cổng ra ngoài. PostgreSQL, Prometheus, Loki, exporter, Grafana và backend nằm trong mạng Docker nội bộ, vì cổng do Docker công khai có thể vượt qua quy tắc UFW. Người dùng vào Grafana qua reverse proxy, không vào cổng Grafana trực tiếp |
| SEC-16 | Dùng HTTPS với chứng chỉ hợp lệ và tự gia hạn. HTTP chuyển hướng sang HTTPS. Bật HSTS |
| SEC-17 | Bật WAF ModSecurity với OWASP CRS, chạy ở chế độ ghi nhận trước rồi chuyển sang chế độ chặn. Ngoại lệ cho API lưu cấu hình, nếu cần, chỉ áp dụng hẹp cho đúng tham số đó |
| SEC-18 | Giới hạn tần suất yêu cầu tại reverse proxy, chặt hơn với API đăng nhập của web vận hành và trang đăng nhập Grafana |
| SEC-19 | SSH chỉ cho đăng nhập bằng khóa, tắt đăng nhập root và đăng nhập bằng mật khẩu. Dùng Fail2ban hoặc công cụ tương đương |
| SEC-20 | Bật cập nhật bảo mật tự động, gỡ dịch vụ không dùng |
| SEC-21 | Container ứng dụng chạy bằng người dùng không phải root, bật `no-new-privileges`, bỏ capability thừa và dùng hệ thống tệp chỉ đọc khi có thể |
| SEC-22 | Secret cấp qua biến môi trường hoặc file secret lúc triển khai, không đưa vào Git. Token Telegram hoặc mật khẩu SMTP của Grafana cấp bằng secret, không ghi trong file dashboard |
| SEC-23 | Grafana được công khai qua reverse proxy tại đường dẫn `/grafana/`, bắt buộc đăng nhập. Endpoint Actuator không công khai |
| SEC-24 | Tài khoản cơ sở dữ liệu của ứng dụng chỉ có quyền cần thiết. Với `audit_logs`, ứng dụng chỉ được đọc và thêm; việc dọn bản ghi quá hạn do một tác vụ riêng thực hiện |

### 7.4. CI/CD

| Mã | Yêu cầu |
| :---- | :---- |
| OPS-01 | Mỗi pull request kích hoạt CI: kiểm tra định dạng mã, build, chạy kiểm thử và quét bảo mật |
| OPS-02 | Khi merge vào `main`, pipeline build image, gắn tag theo commit và đẩy lên registry |
| OPS-03 | Triển khai tự động lên VPS bằng Docker Compose, sau đó kiểm tra healthcheck |
| OPS-04 | Có cách quay lại phiên bản trước bằng tag image cũ. Thay đổi lược đồ cơ sở dữ liệu phải tương thích ngược trong một bản phát hành |
| OPS-05 | Tài khoản triển khai trên VPS tách riêng và thông tin xác thực lưu trong GitHub Secrets |

```mermaid
flowchart LR
    PR[Pull request] --> CI[Lint, build, test]
    CI --> Scan[Quét bảo mật]
    Scan --> Merge[Merge vào main]
    Merge --> Image[Build và đẩy image]
    Image --> Deploy[Triển khai lên VPS]
    Deploy --> Health{Healthcheck đạt?}
    Health -->|Có| Done[Hoàn tất]
    Health -->|Không| Rollback[Quay lại bản trước]
```

### 7.5. Giám sát chính ứng dụng quản trị

| Mã | Yêu cầu |
| :---- | :---- |
| OPS-06 | Backend ghi log có cấu trúc dạng JSON, kèm mã truy vết yêu cầu. Log của backend, reverse proxy và WAF được đưa vào Loki |
| OPS-07 | Backend xuất metric về số lượng yêu cầu, tỷ lệ lỗi, độ trễ, bộ nhớ JVM và kết nối cơ sở dữ liệu |
| OPS-08 | Có dashboard Grafana nội bộ được cấp sẵn bằng file cấu hình, hiển thị các metric trên và trạng thái các thành phần. Dashboard này nằm folder `internal` |
| OPS-09 | Một dịch vụ giám sát uptime đặt ngoài VPS kiểm tra endpoint công khai và gửi cảnh báo, để vẫn phát hiện được khi toàn bộ VPS ngừng hoạt động |
| OPS-10 | Có cảnh báo nội bộ khi tỷ lệ lỗi 5xx tăng cao, một thành phần lõi ngừng chạy hoặc chứng chỉ HTTPS sắp hết hạn. Các cảnh báo này chạy trên Grafana, tách folder với cảnh báo tài nguyên máy chủ nếu cần |

---

## 8. Tổ chức nhóm

### 8.1. Phân công

Mỗi thành viên phụ trách trọn vẹn một số nhóm chức năng, gồm cả giao diện hoặc cấu hình Grafana, backend nếu có, và kiểm thử, cùng một mảng dùng chung. Cách chia này giúp cả ba người đều có mã nguồn để commit hằng tuần.

| Thành viên | Nhóm chức năng | Mảng dùng chung | Phần báo cáo |
| :---- | :---- | :---- | :---- |
| Thành viên 1 | AUTH, AUD, CTR | Khung frontend, bố cục responsive, bộ thành phần chung | Giao diện vận hành, phân quyền, container |
| Thành viên 2 | MON, SVC | Agent, Prometheus, exporter, dashboard Grafana máy chủ | Kiến trúc, giám sát, cấu hình dịch vụ |
| Thành viên 3 | LOG, ALR | Hạ tầng VPS, CI/CD, bảo mật máy chủ, Loki, Grafana Alerting, giám sát nội bộ | Triển khai, bảo mật, log và cảnh báo |

Thành viên 3 có mảng dùng chung nặng hơn nên phụ trách ít yêu cầu chức năng web hơn. MON, LOG và ALR vẫn là phần việc thật: provisioning dashboard, quyền folder, che secret trong Alloy, alert rule và contact point. Cuối mỗi giai đoạn, nhóm so sánh khối lượng thực tế và chuyển bớt thẻ việc khi có chênh lệch. Cả nhóm cùng tham gia kiểm thử chéo và diễn tập demo.

### 8.2. Các giai đoạn

Thời lượng cụ thể do nhóm điền theo lịch của môn học.

| Giai đoạn | Kết quả cần đạt |
| :---- | :---- |
| 1. Khởi tạo | Chốt SRS, dựng repo, Trello, khung dự án, thiết kế phác thảo giao diện, VPS và CI/CD cơ bản |
| 2. Nền tảng | AUTH, dashboard Grafana máy chủ, khung Agent, xem danh sách dịch vụ và container |
| 3. Chức năng lõi | Hoàn thành các yêu cầu Bắt buộc của LOG, SVC, CTR, ALR, AUD |
| 4. Hoàn thiện | Yêu cầu Nên có, rà soát giao diện mobile, hardening, quét và vá lỗ hổng |
| 5. Nghiệm thu | Kiểm thử tổng thể, viết báo cáo, chuẩn bị hỏi đáp và diễn tập demo |

### 8.3. Quy trình trên Trello

- Các cột: `Backlog`, `Tuần này`, `Đang làm`, `Chờ review`, `Hoàn thành`.
- Mỗi thẻ có mã yêu cầu, một người phụ trách, hạn hoàn thành, ước lượng, tiêu chí nghiệm thu và liên kết pull request.
- Mỗi người giữ tối đa 2 thẻ ở cột `Đang làm`.
- Đầu tuần nhóm họp ngắn để chọn việc. Cuối tuần rà soát tiến độ và cập nhật bảng.
- Một thẻ chỉ được coi là hoàn thành khi đạt tiêu chí nghiệm thu, đã qua review, CI thành công và đã triển khai lên VPS.

### 8.4. Quy ước GitHub

- Dùng một repo chứa `frontend/`, `backend/`, `agent/`, `deploy/` và `docs/`.
- Nhánh `main` được bảo vệ. Mọi thay đổi đi qua pull request có ít nhất một người khác duyệt và CI thành công.
- Tên nhánh theo dạng `feat/CTR-04-restart-container`, `fix/...`, `chore/...`, `docs/...`.
- Commit theo Conventional Commits, ví dụ `feat(container): thêm thao tác restart`.
- Mỗi thành viên commit bằng tài khoản GitHub của mình và có commit có nội dung thực chất trong mọi tuần kể từ tuần 5 của môn học.
- Việc viết tài liệu, dashboard Grafana và cấu hình hạ tầng cũng được đưa vào repo để ghi nhận đóng góp.
- Cuối mỗi tuần kiểm tra lịch sử commit của từng người.

---

## 9. Đối chiếu tiêu chí chấm điểm

Bảng dưới giữ nguyên số thứ tự của bảng tiêu chí gốc (bảng gốc không có mục 5).

| Mục | Tiêu chí | Điểm | Đáp ứng trong tài liệu | Minh chứng |
| :---- | :---- | :---- | :---- | :---- |
| 1 | FE: Chương trình giao diện đẹp | 5 | Mục 4.1, UX-01, UX-04 đến UX-10 | Bản demo web vận hành, ảnh chụp màn hình |
| 2 | FE: Giao diện hiển thị phù hợp trên thiết bị di động | 5 | UX-03 | Demo web vận hành trên điện thoại thật |
| 3 | BE: Chức năng đa dạng, đáp ứng bài toán | 20 | Mục 2, 3.1, 3.4, 3.5, 3.7 và 6.5 | Demo điều khiển, cấu hình, phân quyền, audit; tài liệu OpenAPI; kết quả kiểm thử |
| 4 | Công nghệ sử dụng có độ phức tạp, đáp ứng yêu cầu bài toán | 5 | Mục 6.1 đến 6.3 | Sơ đồ kiến trúc, Grafana, Prometheus, Loki, Agent |
| 6 | Báo cáo mô tả bài toán, chức năng, văn phong phù hợp (10-20 trang) | 10 | Mục 1 đến 7 là nguồn nội dung; dàn ý ở mục 9.1 | File báo cáo |
| 7 | Trả lời hợp lý và chính xác các câu hỏi | 10 | Mục 9.2 | Phần hỏi đáp trực tiếp |
| 8 | Phân công công việc đồng đều, có công cụ quản lý tiến độ | 10 | Mục 8.1 đến 8.3 | Bảng Trello được cập nhật xuyên suốt |
| 9 | Mọi thành viên đều commit code hằng tuần từ tuần 5 trên GitHub | 10 | Mục 8.4 | Lịch sử commit và pull request |
| 10 | Triển khai online + CI/CD | 5 | OPS-01 đến OPS-05 | Đường dẫn truy cập web vận hành và Grafana, lịch sử chạy pipeline |
| 11 | Rà quét lỗ hổng và khắc phục | 5 | SEC-08 đến SEC-13 | Sổ theo dõi và báo cáo quét trước/sau |
| 12 | Tường lửa / WAF / hardening máy chủ | 10 | SEC-14 đến SEC-25 | Cấu hình, checklist hardening, điểm Lynis trước/sau |
| 13 | Giám sát & cảnh báo (log, metric, uptime) | 5 | Mục 3.2, 3.3, 3.6, OPS-06 đến OPS-10 | Dashboard Grafana, log, uptime, thông báo cảnh báo nhận được |
| 14 | Tích hợp AI có ý nghĩa vào sản phẩm (Bonus) | 5 | Chưa thực hiện, xem mục 10.3 | Không áp dụng |

Nhóm D được ghi tổng 25 điểm trong khi các mục 10 đến 14 cộng lại là 30. Tài liệu hiểu rằng 25 điểm đến từ các mục 10 đến 13 và mục 14 là điểm thưởng. Nhóm nên xác nhận lại cách tính với giảng viên.

Điểm giao diện và mobile được chứng minh trên web vận hành. Điểm giám sát và cảnh báo được chứng minh trên Grafana. Khi demo phải mở cả hai giao diện.

### 9.1. Dàn ý gợi ý cho báo cáo

| Phần | Nội dung | Số trang dự kiến |
| :---- | :---- | :---- |
| 1 | Giới thiệu bài toán, mục tiêu, phạm vi, khảo sát Portainer, Cockpit và Grafana | 2 |
| 2 | Phân tích yêu cầu và ca sử dụng | 3 |
| 3 | Kiến trúc, công nghệ và thiết kế dữ liệu | 3 |
| 4 | Kết quả xây dựng web vận hành và dashboard Grafana | 4 |
| 5 | Triển khai, bảo mật và giám sát | 3 |
| 6 | Kiểm thử, phân công, hạn chế và hướng phát triển | 2 |

### 9.2. Chuẩn bị hỏi đáp

Mỗi thành viên cần giải thích được kiến trúc chung và phần mình phụ trách. Các câu hỏi nên chuẩn bị:

- Vì sao cần backend và giao diện riêng khi đã có Grafana?
- Vì sao tách Grafana cho quan sát và web React cho vận hành, thay vì làm hết trên một giao diện?
- Prometheus thu thập metric như thế nào và phần trăm CPU được tính ra sao?
- Vì sao tách Agent và điều gì xảy ra nếu backend bị chiếm quyền?
- Hệ thống xử lý thế nào khi cấu hình mới làm dịch vụ lỗi hoặc hai người cùng sửa?
- Grafana Alerting tránh gửi cảnh báo lặp lại như thế nào?
- Ai phát hiện sự cố khi chính hệ thống giám sát ngừng hoạt động?
- Grafana OSS hạn chế quyền Viewer xem log ra sao, và giới hạn nào còn lại?
- WAF và tường lửa khác nhau ở điểm nào? Nhóm đã tìm và sửa lỗ hổng nào?

Câu trả lời khung cho câu hỏi Grafana: Grafana mạnh ở dashboard, log và cảnh báo, nên nhóm dùng lại. Grafana không start/stop dịch vụ theo allowlist, không sửa cấu hình có kiểm tra và hoàn tác, không bảo vệ container lõi, không ghi audit log thao tác vận hành. Vì vậy vẫn cần backend và web riêng.

---

## 10. Rủi ro, kịch bản demo và hướng phát triển

### 10.1. Rủi ro

| Rủi ro | Ảnh hưởng | Cách giảm thiểu |
| :---- | :---- | :---- |
| Không có VPS hoặc kinh phí thuê | Khó đạt mục 10 và 12 | Xác nhận hạ tầng ngay giai đoạn 1; tìm gói ưu đãi sinh viên hoặc hỏi giảng viên phương án thay thế |
| VPS thiếu RAM | Hệ thống chậm hoặc dừng | Giới hạn bộ nhớ từng container, giảm thời gian lưu, dùng Agent gọn nhẹ |
| Lộ quyền điều khiển máy chủ | Máy chủ bị chiếm quyền | Allowlist, Agent tách riêng, kiểm thử phân quyền |
| Cấu hình sai làm mất quyền truy cập | Gián đoạn demo | Tách dịch vụ demo khỏi reverse proxy, giữ sẵn console của nhà cung cấp VPS |
| WAF chặn nhầm yêu cầu hợp lệ | Chức năng lỗi sau triển khai | Chạy chế độ ghi nhận và kiểm thử lại toàn bộ luồng |
| Phạm vi quá lớn | Trễ tiến độ | Hoàn thành nhóm Bắt buộc trước; không tự viết lại dashboard Grafana |
| Hai giao diện, hai lần đăng nhập | Demo chậm, người dùng nhầm tài khoản | Đặt liên kết rõ trên web vận hành, chuẩn bị sẵn hai tài khoản demo |
| Quyền Grafana OSS không khớp RBAC ứng dụng | Viewer có thể thấy dữ liệu không mong muốn | Tách folder, tắt anonymous, che secret ở Alloy, nêu giới hạn khi bảo vệ |
| Grafana bị mở công khai | Tăng bề mặt tấn công | Reverse proxy, HTTPS, bắt buộc đăng nhập, giới hạn tần suất trang login, không mở cổng Grafana trực tiếp |
| Môi trường phát triển trên Windows khác Linux | Lỗi tích hợp Agent | Phát triển và kiểm thử Agent trên máy ảo Linux hoặc VPS thử nghiệm |

### 10.2. Kịch bản demo

Chuẩn bị trước một dịch vụ Nginx demo, vài container mẫu, một container tạo tải CPU, và hai bộ tài khoản: web vận hành và Grafana.

1. Đăng nhập web vận hành bằng Admin và giới thiệu trang tổng quan.
2. Mở Grafana, tạo tải CPU và quan sát biểu đồ tăng.
3. Chờ cảnh báo CPU trên Grafana, cho xem thông báo nhận được.
4. Mở dashboard log trên Grafana, lọc theo mức lỗi.
5. Quay lại web vận hành, restart một container trên điện thoại. Cho thấy container lõi được bảo vệ.
6. Sửa cấu hình dịch vụ với nội dung sai để thấy lỗi kiểm tra, sau đó áp dụng bản đúng và khôi phục bản cũ.
7. Đăng nhập Viewer trên web vận hành để minh họa giới hạn quyền. Đăng nhập `grafana-viewer` để cho thấy không vào được folder log. Xem audit log bằng Admin.
8. Trình bày pipeline CI/CD, kết quả quét lỗ hổng, cấu hình tường lửa, WAF và dashboard Grafana nội bộ.

Nhóm chuẩn bị thêm video quay sẵn phòng khi mạng hoặc VPS gặp sự cố.

### 10.3. Hướng phát triển

- **Đăng nhập một lần:** auth proxy hoặc SSO giữa web vận hành và Grafana.
- **Tích hợp AI:** tóm tắt log lỗi, giải thích nguyên nhân có thể của sự cố và gợi ý hướng xử lý. Dữ liệu gửi đi phải được che thông tin nhạy cảm và AI không tự thực hiện thao tác trên máy chủ.
- **Nhiều máy chủ:** mỗi máy chạy một Agent kết nối về trung tâm, phân quyền theo máy chủ hoặc nhóm máy chủ.
- Phát hiện bất thường dựa trên dữ liệu lịch sử.
- Mở rộng quản lý Docker Compose và lịch bảo trì định kỳ.
- Nhúng panel Grafana vào web vận hành nếu sau này muốn một giao diện thống nhất hơn.

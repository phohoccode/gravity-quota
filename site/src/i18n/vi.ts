import type { SiteContent } from "./types";

export const viContent: SiteContent = {
  lang: "vi",
  meta: {
    title: "GravityQuota — Theo dõi Hạn mức Google Antigravity trên Windows",
    description:
      "Theo dõi hạn mức Google Antigravity, quản lý nhiều tài khoản, xem thời gian khôi phục và lịch sử sử dụng trên Windows.",
    skipToContent: "Chuyển tới nội dung chính",
  },
  nav: {
    brand: "GravityQuota",
    links: [
      { label: "Tính năng", href: "#capabilities" },
      { label: "Giao diện", href: "#gallery" },
      { label: "Ứng dụng", href: "#use-cases" },
      { label: "Bảo mật", href: "#trust" },
      { label: "Hỏi đáp", href: "#faq" },
    ],
    langSwitchLabel: "EN",
    langSwitchHref: "/",
    themeToggleLabel: "Chuyển giao diện Sáng hoặc Tối",
    ctaLabel: "Tải về",
    ctaHref: "#download",
  },
  hero: {
    eyebrow: "Windows x64 · Mã nguồn mở · Chạy trên máy bạn",
    titleLine1: "Nắm rõ hạn mức AI.",
    titleLine2: "Chủ động mọi công việc.",
    description:
      "Theo dõi hạn mức Google Antigravity, quản lý nhiều tài khoản tại một nơi và biết chính xác khi nào bạn có thể tiếp tục sử dụng AI.",
    primaryCta: "Tải GravityQuota",
    secondaryCta: "Xem cách hoạt động",
    devPromptLabel: "Dành cho developer:",
    devCliLinkLabel: "CLI & xuất JSON",
    devDocsLinkLabel: "Tài liệu kỹ thuật",
    devDocsLinkHref: "https://github.com/phohoccode/gravity-quota#readme",
  },
  capabilities: {
    eyebrow: "Khả năng chính",
    title: "Mọi thông tin quota, tại một nơi.",
    description:
      "Đơn giản cho người dùng hằng ngày, đồng thời đủ chiều sâu với dòng lệnh và biểu đồ khi bạn cần kiểm soát kỹ hơn.",
    items: [
      {
        number: "01",
        icon: "monitor",
        title: "Theo dõi hạn mức AI",
        description:
          "Biết ngay hạn mức còn lại của các nhóm mô hình AI mà phiên Antigravity của bạn đang báo cáo.",
        condition: "Hiển thị đúng các nhóm mô hình từ phiên của bạn",
        actionLabel: "Xem giao diện",
        actionTarget: "#gallery",
      },
      {
        number: "02",
        icon: "users",
        title: "Quản lý nhiều tài khoản",
        description:
          "Theo dõi hạn mức của nhiều tài khoản Google Antigravity tại một nơi mà không cần đăng xuất qua lại.",
        condition: "Yêu cầu ổ đĩa NTFS cục bộ trên Windows",
        actionLabel: "Xem bảo mật",
        actionTarget: "#trust",
      },
      {
        number: "03",
        icon: "clock",
        title: "Biết thời gian khôi phục",
        description:
          "Dễ dàng kiểm tra mốc giờ và đồng hồ đếm ngược để biết khi nào hạn mức AI được cấp lại.",
        condition: "Hiển thị mốc khôi phục từ nhà cung cấp",
        actionLabel: "Xem dashboard",
        actionTarget: "#gallery",
      },
      {
        number: "04",
        icon: "refresh",
        title: "Cập nhật thông tin thuận tiện",
        description:
          "Tự động kiểm tra lại theo nhịp hợp lý hoặc bấm làm mới bất cứ lúc nào để nắm trạng thái gần nhất.",
        condition: "Hỗ trợ Adaptive, Theo chu kỳ hoặc Thủ công",
        actionLabel: "Xem trạng thái",
        actionTarget: "#trust",
      },
      {
        number: "05",
        icon: "chart",
        title: "Theo dõi lịch sử sử dụng",
        description:
          "Quan sát sự thay đổi hạn mức từ 1 giờ đến 90 ngày, so sánh tài khoản và ước lượng thời gian còn lại.",
        condition: "Lưu trên máy; ước tính chỉ mang tính tham khảo",
        actionLabel: "Xem biểu đồ",
        actionTarget: "#gallery",
      },
      {
        number: "06",
        icon: "bell",
        title: "Cảnh báo & lệnh cho developer",
        description:
          "Thu gọn xuống khay Windows để nhận thông báo khi sắp cạn, hoặc gọi lệnh lấy JSON vào script riêng.",
        condition: "Có sẵn script cài vào PATH trên Windows",
        actionLabel: "Xem chế độ CLI",
        actionTarget: "#gallery-cli",
      },
    ],
  },
  gallery: {
    eyebrow: "Trình diễn sản phẩm",
    title: "Xem trực quan trước khi cài đặt",
    description:
      "Ảnh chụp nguyên bản từ GravityQuota v0.5.0 với dữ liệu minh họa để bạn thấy rõ thanh hạn mức, giờ reset, cảnh báo và biểu đồ.",
    zoomLabel: "Phóng lớn ảnh",
    cliTabLabel: "CLI & Developer Mode",
    cliEyebrow: "Trải nghiệm Developer",
    cliTitle: "Theo dõi quota ngay trong môi trường phát triển của bạn",
    cliDescription:
      "Dùng giao diện terminal tương tác (TUI) bằng phím tắt hoặc gọi các lệnh gq đã kiểm chứng trực tiếp từ PowerShell và workflow tự động.",
    cliTuiSummary:
      "Phím tắt TUI: / lọc tài khoản · O tổng quan nhiều tài khoản · F4 lịch sử & biểu đồ · M thao tác · S cài đặt · T khay hệ thống.",
    cliDocsLinkLabel: "Xem đầy đủ lệnh CLI trên GitHub",
    cliDocsLinkHref: "https://github.com/phohoccode/gravity-quota#5-c%C3%A1c-l%E1%BB%87nh-cli-ph%E1%BB%95-bi%E1%BA%BFn",
    copyLabel: "Sao chép",
    copiedLabel: "Đã chép",
    screens: [
      {
        id: "gal-dashboard",
        tabLabel: "Dashboard",
        title: "Bảng điều khiển chính (Dữ liệu minh họa)",
        caption:
          "Đối chiếu các tài khoản cùng thanh hạn mức theo từng nhóm mô hình AI, mốc giờ khôi phục và trạng thái cập nhật.",
        image: "/images/dashboard-windows-terminal.png",
        width: 1119,
        height: 632,
        alt: "Màn hình chính GravityQuota trong Windows Terminal với dữ liệu minh họa hạn mức và đồng hồ reset",
      },
      {
        id: "gal-tray",
        tabLabel: "System Tray & Cảnh báo",
        title: "Khay hệ thống & Thông báo (Dữ liệu minh họa)",
        caption:
          "Icon GQ đổi màu xanh, vàng, đỏ, xám theo trạng thái kèm thông báo Windows gợi ý tài khoản dự phòng còn nhiều hạn mức.",
        image: "/images/tray-and-alerts.png",
        width: 1120,
        height: 520,
        alt: "Các trạng thái icon System Tray và thông báo Windows Toast của GravityQuota",
      },
      {
        id: "gal-analytics",
        tabLabel: "Analytics (F4)",
        title: "Biểu đồ lịch sử & mốc reset (Dữ liệu minh họa)",
        caption:
          "Theo dõi mức giảm theo điểm phần trăm (1h–90d), các điểm reset (R) và ước tính thời gian dùng còn lại.",
        image: "/images/analytics-windows-terminal.png",
        width: 1119,
        height: 632,
        alt: "Màn hình biểu đồ lịch sử F4 của GravityQuota trong Windows Terminal",
      },
      {
        id: "gal-actions",
        tabLabel: "Actions (M)",
        title: "Menu thao tác nhanh (Dữ liệu minh họa)",
        caption:
          "Nhấn M để làm mới tất cả tài khoản, tìm kiếm, thêm mới, đăng nhập lại, đổi tên hoặc gỡ hồ sơ gọn gàng.",
        image: "/images/actions-windows-terminal.png",
        width: 1119,
        height: 632,
        alt: "Hộp thoại Actions M của GravityQuota trong Windows Terminal",
      },
      {
        id: "gal-settings",
        tabLabel: "Settings (S)",
        title: "Cài đặt làm mới, lịch sử & cảnh báo (Dữ liệu minh họa)",
        caption:
          "Nhấn S để chọn chế độ làm mới Adaptive/Fixed/Manual, thời gian lưu lịch sử và ngưỡng cảnh báo desktop.",
        image: "/images/settings-windows-terminal.png",
        width: 1119,
        height: 632,
        alt: "Màn hình Settings S của GravityQuota trong Windows Terminal",
      },
    ],
    cliSnippets: [
      {
        label: "Lấy trạng thái mọi tài khoản dạng JSON",
        command: "gq quota --json",
        summary: "Xuất thông tin quota, trạng thái (live/cached/stale) và giờ reset có cấu trúc ra stdout.",
      },
      {
        label: "Làm mới dữ liệu trực tiếp cho một profile",
        command: "gq refresh work",
        summary: "Yêu cầu cập nhật mới trực tiếp cho tài khoản bạn chỉ định.",
      },
      {
        label: "Phân tích mức tiêu thụ cục bộ",
        command: "gq analytics work --range 24h --json",
        summary: "Tính toán mức giảm theo điểm phần trăm và mốc reset từ dữ liệu SQLite trên máy.",
      },
      {
        label: "Xuất lịch sử 7 ngày ra tệp CSV",
        command: "gq history export work --range 7d --format csv --out work-history.csv",
        summary: "Ghi tệp CSV an toàn trong thư mục exports riêng mà không gọi thêm yêu cầu mạng.",
      },
      {
        label: "Chạy ngầm ở khay hệ thống Windows",
        command: "gq tray -d --account work",
        summary: "Ghim icon GQ theo tài khoản work ở taskbar kèm thông báo Toast khi sắp cạn.",
      },
      {
        label: "Kiểm tra CLI, thư mục và phiên đăng nhập",
        command: "gq doctor",
        summary: "Xác minh Antigravity CLI, quyền thư mục NTFS và tình trạng các phiên đã lưu.",
      },
    ],
  },
  useCases: {
    eyebrow: "Tình huống sử dụng",
    title: "Giải quyết đúng những việc bạn gặp mỗi ngày",
    description:
      "Chủ động sắp xếp công việc với AI trên Google Antigravity mà không cần lặp lại thao tác kiểm tra thủ công.",
    items: [
      {
        icon: "code",
        context: "Lập trình cùng AI",
        title: "Theo dõi hạn mức ngay khi đang viết code",
        benefit:
          "Nắm mức quota còn lại ngay tại khay Windows hoặc terminal mà không cần mở thêm nhiều cửa sổ hay trình duyệt.",
        note: "Thông báo chỉ gửi một lần mỗi chu kỳ reset để tránh làm phiền.",
      },
      {
        icon: "briefcase",
        context: "Nhiều tài khoản",
        title: "Không còn phải kiểm tra từng tài khoản",
        benefit:
          "Xem toàn bộ tài khoản cá nhân và công việc ở một nơi để biết tài khoản nào đã sẵn sàng cho tác vụ tiếp theo.",
        note: "Các phiên lưu tách biệt; ứng dụng không tự động chuyển tài khoản trong IDE.",
      },
      {
        icon: "clock",
        context: "Phiên làm việc dài",
        title: "Chủ động kế hoạch trước khi chạm giới hạn",
        benefit:
          "Kiểm tra đồng hồ khôi phục và tốc độ dùng gần đây trước khi bắt đầu refactor lớn hoặc phiên debug kéo dài.",
        note: "Giúp hạn chế gián đoạn giữa chừng khi bạn sắp xếp theo khung reset.",
      },
      {
        icon: "layers",
        context: "Lựa chọn mô hình AI",
        title: "Chọn đúng nhóm mô hình phù hợp công việc",
        benefit:
          "Quan sát hạn mức của từng nhóm mô hình để phân bổ tác vụ nặng và nhẹ hợp lý trong ngày.",
        note: "Hiển thị trung thực các nhóm và phần trăm do Antigravity cung cấp.",
      },
    ],
  },
  trust: {
    eyebrow: "Hiệu suất, Độ tin cậy & Quyền riêng tư",
    title: "Nhẹ máy. Minh bạch cách xử lý tài khoản.",
    description:
      "Xử lý trên máy tính Windows của bạn, phân biệt rõ dữ liệu mới hay đã lưu, và không có máy chủ thu thập dữ liệu bên ngoài.",
    metrics: [
      {
        value: "~20",
        unit: "MB",
        label: "RAM khi chạy nhàn rỗi",
        note: "Đo working set (19.6–20.9 MB) trong 3 cửa sổ quan sát 60 giây",
      },
      {
        value: "0.76",
        unit: "ms",
        label: "Dựng khung hình giao diện",
        note: "Đo giả lập với 500 profile ở kích thước terminal 120×40",
      },
      {
        value: "29.5",
        unit: "ms",
        label: "Khởi động lệnh CLI trung vị",
        note: "Đo qua 30 lần chạy lệnh gq version trên Windows 11",
      },
      {
        value: "0",
        unit: "telemetry",
        label: "Máy chủ theo dõi bên ngoài",
        note: "Không gửi dữ liệu sử dụng, không đồng bộ đám mây hay phân tích ngầm",
      },
    ],
    benchmarkNote:
      "Số liệu đo trên Windows 11 (Intel Core i5-11400H, Go 1.27.5) bằng môi trường giả lập/nhàn rỗi cục bộ. Tốc độ thực tế phụ thuộc cấu hình máy và Antigravity CLI.",
    benchmarkLinkLabel: "Xem báo cáo hiệu suất đầy đủ trên GitHub",
    benchmarkLinkHref:
      "https://github.com/phohoccode/gravity-quota/blob/main/docs/audit/PERFORMANCE_REPORT.md",
    freshnessTitle: "Phân biệt rõ trạng thái cập nhật dữ liệu",
    freshnessDescription:
      "GravityQuota làm mới theo chu kỳ hoặc khi bạn yêu cầu — luôn báo rõ nếu đang hiển thị dữ liệu đã lưu từ trước.",
    freshnessStates: [
      {
        state: "Live",
        tone: "emerald",
        customerMeaning: "Dữ liệu mới nhất vừa được lấy trực tiếp từ Antigravity.",
      },
      {
        state: "Cached",
        tone: "accent",
        customerMeaning: "Thông tin vừa lưu gần đây được dùng lại để tránh gửi lặp yêu cầu.",
      },
      {
        state: "Stale",
        tone: "amber",
        customerMeaning: "Dữ liệu lưu từ lần trước vì lượt làm mới mới nhất chưa xong hoặc đang chờ thử lại.",
      },
      {
        state: "Unavailable",
        tone: "muted",
        customerMeaning: "Chưa có dữ liệu hoặc tài khoản cần đăng nhập lại với Google.",
      },
    ],
    privacyItems: [
      {
        title: "Đăng nhập trình duyệt, không hỏi mật khẩu",
        description:
          "Bạn đăng nhập Google qua Antigravity CLI (agy) chính thức trên trình duyệt. GravityQuota không bao giờ yêu cầu mật khẩu Google.",
      },
      {
        title: "Lưu trên máy bạn, chỉ đọc thông tin quota",
        description:
          "Chỉ đọc hạn mức và giờ reset lưu vào %LOCALAPPDATA%\\GravityQuota. Không gửi dữ liệu ra máy chủ ngoài và không chỉnh sửa tài khoản Google.",
      },
      {
        title: "Gỡ tài khoản bất cứ lúc nào",
        description:
          "Xóa nhanh một tài khoản khỏi ứng dụng (TUI hoặc gq remove) để dọn phiên cục bộ mà không ảnh hưởng đến tài khoản Google thật của bạn.",
      },
    ],
    deepDiveSummary: "Dành cho developer: Bảng đo kiểm, giới hạn lưu trữ & tài liệu bảo mật",
    deepDiveColumns: ["Hạng mục đo", "Kết quả ghi nhận", "Phạm vi kiểm thử"],
    deepDiveRows: [
      ["Dựng khung TUI (1 profile, 120×40)", "0.60 ms / khung", "Dữ liệu tổng hợp Live/Cached/Stale"],
      ["Dựng khung TUI (500 profile, 120×40)", "0.76 ms / khung", "Benchmark giả lập (-benchtime=200ms)"],
      ["Lịch làm mới Adaptive (6 profile / 1h)", "259 lượt giả lập", "30s tài khoản chọn / 120s nền kèm jitter"],
      ["Cơ sở dữ liệu lịch sử & export", "SQLite cục bộ + exports/", "Không lưu token/email; ghi CSV/JSON an toàn"],
    ],
    deepDiveBoundary:
      "Tách biệt dữ liệu dùng quyền thư mục riêng trên Windows NTFS và kiểm tra liên kết tệp; đây là cách ly mức hệ thống tệp, không phải mã hóa chống quản trị viên máy.",
    devDocsTitle: "Tài liệu kỹ thuật & kiểm toán bảo mật:",
    devDocsLinks: [
      { label: "Privacy & Isolation", href: "https://github.com/phohoccode/gravity-quota/blob/main/docs/analytics/PRIVACY.md" },
      { label: "Data Retention", href: "https://github.com/phohoccode/gravity-quota/blob/main/docs/analytics/DATA_RETENTION.md" },
      { label: "Security Audit", href: "https://github.com/phohoccode/gravity-quota/blob/main/docs/audit/SECURITY_AUDIT.md" },
      { label: "Threat Model", href: "https://github.com/phohoccode/gravity-quota/blob/main/docs/audit/THREAT_MODEL.md" },
      { label: "Analytics Architecture", href: "https://github.com/phohoccode/gravity-quota/blob/main/docs/analytics/ARCHITECTURE.md" },
    ],
  },
  gettingStarted: {
    eyebrow: "Cách bắt đầu",
    title: "Bắt đầu chỉ với ba bước đơn giản",
    description:
      "Tải bản phù hợp cho Windows, xác thực qua Antigravity chính thức và xem hạn mức mọi tài khoản tại một nơi.",
    steps: [
      {
        number: "01",
        title: "Cài đặt GravityQuota",
        description:
          "Tải gói ZIP cho Windows (kèm script install-windows.ps1) hoặc chạy trực tiếp tệp gq.exe.",
      },
      {
        number: "02",
        title: "Kết nối tài khoản",
        description:
          "Nếu máy chưa có công cụ agy, chọn Set up → Install ngay trong app, rồi nhấn A để đăng nhập Google trên trình duyệt.",
      },
      {
        number: "03",
        title: "Theo dõi hạn mức",
        description:
          "Xem ngay hạn mức còn lại và giờ khôi phục, hoặc nhấn T bất cứ lúc nào để ghim ở khay hệ thống Windows.",
      },
    ],
    requirementsTitle: "Điều kiện bắt buộc để chạy",
    requirementsList: [
      "Windows 10 hoặc Windows 11 (64-bit)",
      "Ổ đĩa định dạng NTFS cục bộ để lưu các phiên tách biệt",
      "Google Antigravity CLI chính thức (agy — có thể cài ở lần chạy đầu)",
    ],
    modalButtonLabel: "Xem bảng phím tắt & giới hạn phạm vi",
    modalTitle: "Phím tắt Dashboard & Phạm vi hỗ trợ",
    modalCloseLabel: "Đóng",
    modalShortcutsTitle: "Phím tắt trên giao diện TUI",
    modalShortcuts: [
      { key: "R / Shift+R", action: "Làm mới tài khoản đang chọn / Làm mới tất cả" },
      { key: "M", action: "Mở menu Actions (Thêm, Đăng nhập, Đổi tên, Xóa, Tìm)" },
      { key: "A / L / N / D", action: "Phím tắt Thêm / Đăng nhập lại / Đổi tên / Xóa profile" },
      { key: "O", action: "Mở màn hình tổng quan nhiều tài khoản (Overview)" },
      { key: "F4", action: "Mở màn hình Lịch sử & Biểu đồ tiêu thụ (Analytics)" },
      { key: "T", action: "Thu gọn xuống Windows System Tray theo tài khoản đang chọn" },
      { key: "S", action: "Mở Cài đặt (Chế độ làm mới, Lưu lịch sử, Cảnh báo desktop)" },
      { key: "/ / ? / Q", action: "Lọc tài khoản / Trợ giúp / Thoát ứng dụng" },
    ],
    modalLimitsTitle: "Lưu ý phạm vi & giới hạn",
    modalLimits: [
      "Hiện chỉ hỗ trợ Windows x64 với ổ đĩa NTFS cục bộ (chưa hỗ trợ ổ mạng hoặc FAT32 cho tách phiên).",
      "Không lưu mật khẩu Google hay vượt giới hạn nhà cung cấp — phụ thuộc trực tiếp vào Antigravity CLI (agy).",
      "Lịch sử Analytics chỉ ghi nhận khi làm mới trực tiếp thành công; dự báo tính theo điểm phần trăm và không phải cam kết tuyệt đối.",
    ],
  },
  faq: {
    eyebrow: "Hỏi đáp",
    title: "Giải đáp rõ ràng trước khi bạn dùng",
    description:
      "Thông tin ngắn gọn, trung thực về tính năng, bảo mật tài khoản, giới hạn và hỗ trợ dòng lệnh.",
    docsLinkLabel: "Xem tài liệu đầy đủ trên GitHub",
    docsLinkHref: "https://github.com/phohoccode/gravity-quota#readme",
    items: [
      {
        question: "GravityQuota là gì?",
        answer:
          "GravityQuota (gq) là công cụ mã nguồn mở chạy trên terminal và khay hệ thống Windows giúp theo dõi hạn mức AI còn lại, thời gian khôi phục và lịch sử sử dụng của các tài khoản Google Antigravity.",
      },
      {
        question: "GravityQuota có miễn phí không?",
        answer:
          "Có. Công cụ hoàn toàn miễn phí và phát hành theo giấy phép MIT, không có gói trả phí hay thu thập dữ liệu người dùng.",
      },
      {
        question: "Công cụ hỗ trợ những mô hình AI nào?",
        answer:
          "GravityQuota tự động hiển thị đúng các nhóm mô hình AI và hạn mức mà phiên Google Antigravity của bạn đang báo cáo (như nhóm Gemini hoặc Claude/GPT trên dashboard).",
      },
      {
        question: "Có quản lý được nhiều tài khoản không?",
        answer:
          "Có. Bạn có thể thêm nhiều profile để xem song song trong một bảng điều khiển, mỗi profile được cách ly dữ liệu phiên riêng trên ổ đĩa NTFS Windows.",
      },
      {
        question: "Công cụ có làm tăng hạn mức AI hay tự động chuyển tài khoản không?",
        answer:
          "Không. GravityQuota chỉ hiển thị hạn mức do Antigravity báo cáo, không vượt giới hạn và không tự động đổi tài khoản trong IDE của bạn — công cụ chỉ gợi ý tài khoản dự phòng còn nhiều hạn mức để bạn tự quyết định.",
      },
      {
        question: "Làm thế nào để kết nối tài khoản Google và có an toàn không?",
        answer:
          "Bạn nhấn phím A (hoặc chạy gq login) để đăng nhập trên trình duyệt qua Antigravity CLI chính thức. GravityQuota không hỏi mật khẩu Google, không gửi dữ liệu ra máy chủ ngoài và cho phép xóa hồ sơ cục bộ bất cứ lúc nào.",
      },
      {
        question: "Quota được cập nhật thế nào và vì sao đôi khi chưa mới nhất?",
        answer:
          "Ứng dụng cập nhật theo chu kỳ (Adaptive, Fixed hoặc Manual) và lưu tạm ngắn hạn. Khi chưa tới lượt làm mới hoặc gặp giới hạn tạm thời, giao diện ghi rõ trạng thái Cached hoặc Stale thay vì giả lập dữ liệu mới.",
      },
      {
        question: "Dữ liệu tài khoản được lưu ở đâu?",
        answer:
          "Tất cả profile, cache và cơ sở dữ liệu lịch sử SQLite được lưu cục bộ tại %LOCALAPPDATA%\\GravityQuota trên máy Windows của bạn. Lịch sử không lưu email hay token xác thực.",
      },
      {
        question: "Công cụ hỗ trợ hệ điều hành nào và có cần cài thêm phần mềm không?",
        answer:
          "Hiện tại chỉ hỗ trợ Windows 10/11 (x64) trên ổ đĩa NTFS cục bộ (chưa hỗ trợ macOS hay Linux). Ứng dụng cần Google Antigravity CLI (agy) và hỗ trợ cài ngay ở lần chạy đầu.",
      },
      {
        question: "Vì sao Windows SmartScreen hiện cảnh báo ở lần chạy đầu?",
        answer:
          "Tệp gq.exe hiện chưa được ký chứng chỉ số thương mại. Bạn hãy kiểm tra mã SHA-256 với tệp SHA256SUMS.txt trên GitHub Releases trước khi chọn More info → Run anyway.",
      },
      {
        question: "Developer có thể dùng CLI và JSON Output không?",
        answer:
          "Có. Bạn có thể gọi trực tiếp gq quota --json, gq refresh, gq analytics --json, gq history export --format csv hoặc gq tray -d trong PowerShell và script tự động.",
      },
    ],
  },
  download: {
    eyebrow: "Tải về",
    title: "Cài đặt GravityQuota cho Windows",
    description:
      "Ưu tiên gói cài đặt chuẩn cho mọi người dùng, kèm tùy chọn tệp chạy ngay và build từ mã nguồn cho developer.",
    recommendedBadge: "Khuyên dùng",
    zipTitle: "Gói Windows ZIP + Cài vào PATH",
    zipDesc:
      "Phù hợp cho hầu hết người dùng. Gồm gq.exe và script install-windows.ps1 để chạy lệnh gq ở mọi cửa sổ.",
    zipMetaPrefix: "Windows x64",
    zipCmdLabel: "Chạy sau khi giải nén:",
    zipCmd: ".\\install-windows.ps1",
    zipButton: "Tải gói Windows ZIP",
    exeTitle: "Tệp chạy ngay (Tùy chọn)",
    exeDesc:
      "Chỉ một tệp gq.exe duy nhất không cần cài đặt. Nhấp đúp để mở ngay giao diện theo dõi.",
    exeMetaPrefix: "Windows x64 · 1 tệp",
    exeNote: "Tiện để thử nhanh hoặc chép vào thư mục công cụ cá nhân.",
    exeButton: "Tải gq.exe",
    sourceTitle: "Build từ mã nguồn (Developer)",
    sourceDesc:
      "Kiểm tra mã nguồn Go và biên dịch trực tiếp trên Windows x64 với Go 1.26+.",
    sourceMeta: "Giấy phép MIT · Go 1.26+",
    sourceCmd: "go build -o gq.exe ./cmd/gq",
    sourceButton: "Xem mã nguồn GitHub",
    smartScreenTitle: "Lưu ý Windows SmartScreen",
    smartScreenBody:
      "Do gq.exe chưa ký chứng chỉ Authenticode, Windows có thể hiện cảnh báo \"Windows protected your PC\" ở lần đầu. Hãy kiểm tra mã SHA-256 bên dưới trước khi chọn More info → Run anyway.",
    checksumTitle: "Kiểm tra toàn vẹn tệp (PowerShell)",
    checksumCommand: "Get-FileHash .\\gq.exe -Algorithm SHA256",
    checksumLinkLabel: "Mở tệp SHA256SUMS.txt",
    releaseNotesSummary: "Điểm nổi bật & mã SHA-256 bản phát hành",
    allReleasesLabel: "Xem tất cả bản phát hành & tài liệu trên GitHub",
  },
  finalCta: {
    title: "Nắm rõ mọi hạn mức trước khi bắt đầu phiên làm việc",
    description:
      "Tải bản phát hành mới nhất cho Windows hoặc xem toàn bộ mã nguồn trên GitHub.",
    primaryCta: "Tải GravityQuota",
    secondaryCta: "Xem trên GitHub",
  },
  footer: {
    tagline: "Công cụ theo dõi hạn mức Google Antigravity chạy cục bộ trên Windows.",
    links: [
      { label: "Tài liệu", href: "https://github.com/phohoccode/gravity-quota#readme" },
      { label: "Mã nguồn GitHub", href: "https://github.com/phohoccode/gravity-quota" },
      { label: "Bản phát hành", href: "https://github.com/phohoccode/gravity-quota/releases" },
      { label: "Giấy phép MIT", href: "https://github.com/phohoccode/gravity-quota/blob/main/LICENSE" },
      { label: "Quyền riêng tư", href: "https://github.com/phohoccode/gravity-quota/blob/main/docs/analytics/PRIVACY.md" },
      { label: "Kiểm toán bảo mật", href: "https://github.com/phohoccode/gravity-quota/blob/main/docs/audit/SECURITY_AUDIT.md" },
      { label: "Thông báo bên thứ ba", href: "https://github.com/phohoccode/gravity-quota/blob/main/THIRD_PARTY_NOTICES.md" },
    ],
    copyright: "Copyright © 2026 phohoccode · Phát hành theo giấy phép MIT License.",
    disclaimer:
      "Dự án mã nguồn mở độc lập. Không liên kết, được xác nhận hay tài trợ bởi Google.",
  },
};

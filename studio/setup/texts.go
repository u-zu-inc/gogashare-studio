package main

import "strings"

// The windows of the installer. %s is the folder. Other languages get English.
type text struct{ install, remove, running, failed string }

var texts = map[string]text{
	"en":      {"Install Gogashare Studio on this PC?\n\nNo administrator rights are needed. Studio opens when it is done.\n\n%s", "Remove Gogashare Studio from this PC?\n\nThe games you made and your Gogashare sign-in stay.\n\n%s", "Gogashare Studio is open. Close it, then try again.", "It did not work."},
	"ja":      {"Gogashare Studio をこのPCにインストールしますか？\n\n管理者の権限はいりません。終わるとStudioが開きます。\n\n%s", "Gogashare Studio をこのPCから削除しますか？\n\n作ったゲームと、Gogashareのログインは残ります。\n\n%s", "Gogashare Studio が開いています。閉じてから、もう一度試してください。", "うまくいきませんでした。"},
	"zh-Hans": {"要在这台电脑上安装 Gogashare Studio 吗？\n\n不需要管理员权限。安装完成后会打开 Studio。\n\n%s", "要从这台电脑上移除 Gogashare Studio 吗？\n\n你制作的游戏和 Gogashare 的登录状态会保留。\n\n%s", "Gogashare Studio 正在运行。请关闭后重试。", "操作未成功。"},
	"zh-Hant": {"要在這台電腦上安裝 Gogashare Studio 嗎？\n\n不需要系統管理員權限。安裝完成後會開啟 Studio。\n\n%s", "要從這台電腦移除 Gogashare Studio 嗎？\n\n你製作的遊戲和 Gogashare 的登入狀態會保留。\n\n%s", "Gogashare Studio 正在執行。請關閉後再試一次。", "操作未成功。"},
	"ko":      {"이 PC에 Gogashare Studio를 설치할까요?\n\n관리자 권한은 필요 없습니다. 끝나면 Studio가 열립니다.\n\n%s", "이 PC에서 Gogashare Studio를 제거할까요?\n\n만든 게임과 Gogashare 로그인은 그대로 남습니다.\n\n%s", "Gogashare Studio가 열려 있습니다. 닫은 뒤 다시 시도하세요.", "작업을 완료하지 못했습니다."},
	"es":      {"¿Instalar Gogashare Studio en este PC?\n\nNo hacen falta permisos de administrador. Studio se abrirá al terminar.\n\n%s", "¿Quitar Gogashare Studio de este PC?\n\nSe conservan los juegos que creaste y tu sesión de Gogashare.\n\n%s", "Gogashare Studio está abierto. Ciérralo e inténtalo de nuevo.", "No ha funcionado."},
	"pt":      {"Instalar o Gogashare Studio neste PC?\n\nNão é preciso ser administrador. O Studio abre quando terminar.\n\n%s", "Remover o Gogashare Studio deste PC?\n\nOs jogos que você criou e sua sessão do Gogashare são mantidos.\n\n%s", "O Gogashare Studio está aberto. Feche-o e tente de novo.", "Não funcionou."},
	"fr":      {"Installer Gogashare Studio sur ce PC ?\n\nAucun droit d'administrateur n'est nécessaire. Studio s'ouvrira à la fin.\n\n%s", "Supprimer Gogashare Studio de ce PC ?\n\nVos jeux et votre connexion à Gogashare sont conservés.\n\n%s", "Gogashare Studio est ouvert. Fermez-le, puis réessayez.", "L'opération a échoué."},
	"de":      {"Gogashare Studio auf diesem PC installieren?\n\nAdministratorrechte sind nicht nötig. Studio öffnet sich danach.\n\n%s", "Gogashare Studio von diesem PC entfernen?\n\nDeine Spiele und deine Anmeldung bei Gogashare bleiben erhalten.\n\n%s", "Gogashare Studio ist geöffnet. Schließe es und versuche es noch einmal.", "Das hat nicht geklappt."},
	"ru":      {"Установить Gogashare Studio на этот компьютер?\n\nПрава администратора не нужны. После установки Studio откроется.\n\n%s", "Удалить Gogashare Studio с этого компьютера?\n\nСозданные игры и вход в Gogashare сохранятся.\n\n%s", "Gogashare Studio открыта. Закройте её и попробуйте снова.", "Не получилось."},
	"id":      {"Pasang Gogashare Studio di PC ini?\n\nTidak perlu hak administrator. Studio akan terbuka setelah selesai.\n\n%s", "Hapus Gogashare Studio dari PC ini?\n\nGame buatanmu dan login Gogashare tetap tersimpan.\n\n%s", "Gogashare Studio sedang terbuka. Tutup dulu, lalu coba lagi.", "Tidak berhasil."},
	"vi":      {"Cài Gogashare Studio trên máy tính này?\n\nKhông cần quyền quản trị viên. Studio sẽ mở khi cài xong.\n\n%s", "Gỡ Gogashare Studio khỏi máy tính này?\n\nCác game bạn đã tạo và đăng nhập Gogashare vẫn được giữ lại.\n\n%s", "Gogashare Studio đang mở. Hãy đóng lại rồi thử lại.", "Không thành công."},
	"th":      {"ติดตั้ง Gogashare Studio บนพีซีเครื่องนี้ไหม\n\nไม่ต้องใช้สิทธิ์ผู้ดูแลระบบ เมื่อเสร็จแล้ว Studio จะเปิดขึ้น\n\n%s", "ลบ Gogashare Studio ออกจากพีซีเครื่องนี้ไหม\n\nเกมที่คุณสร้างและการเข้าสู่ระบบ Gogashare จะยังอยู่\n\n%s", "Gogashare Studio เปิดอยู่ กรุณาปิดแล้วลองอีกครั้ง", "ไม่สำเร็จ"},
	"tr":      {"Gogashare Studio bu bilgisayara yüklensin mi?\n\nYönetici izni gerekmez. Bitince Studio açılır.\n\n%s", "Gogashare Studio bu bilgisayardan kaldırılsın mı?\n\nYaptığın oyunlar ve Gogashare oturumun kalır.\n\n%s", "Gogashare Studio açık. Kapatıp yeniden dene.", "İşlem başarısız oldu."},
	"ar":      {"هل تريد تثبيت Gogashare Studio على هذا الكمبيوتر؟\n\nلا يلزم وجود صلاحيات المسؤول. سيُفتح Studio عند الانتهاء.\n\n%s", "هل تريد إزالة Gogashare Studio من هذا الكمبيوتر؟\n\nستبقى الألعاب التي أنشأتها وتسجيل دخولك إلى Gogashare.\n\n%s", "Gogashare Studio مفتوح. أغلقه ثم حاول مرة أخرى.", "لم تنجح العملية."},
	"hi":      {"क्या इस पीसी पर Gogashare Studio इंस्टॉल करें?\n\nएडमिनिस्ट्रेटर अधिकार ज़रूरी नहीं हैं। पूरा होने पर Studio खुलेगा।\n\n%s", "क्या इस पीसी से Gogashare Studio हटाएँ?\n\nआपके बनाए गेम और Gogashare का साइन-इन बना रहेगा।\n\n%s", "Gogashare Studio खुला है। उसे बंद करके फिर कोशिश करें।", "यह नहीं हो पाया।"},
}

func textFor(langs []string) text {
	for _, l := range langs {
		if strings.HasPrefix(l, "zh") {
			if strings.Contains(l, "Hant") || strings.HasSuffix(l, "TW") || strings.HasSuffix(l, "HK") || strings.HasSuffix(l, "MO") {
				return texts["zh-Hant"]
			}
			return texts["zh-Hans"]
		}
		if t, ok := texts[strings.SplitN(l, "-", 2)[0]]; ok {
			return t
		}
	}
	return texts["en"]
}

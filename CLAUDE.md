# wes

Açık kaynaklı, terminalde çalışan bir dosya yöneticisi ve sistem aracı (TUI).
Hedef: Bilgisayarın tamamına tek bir arayüzden erişim. Mole ve superfile'dan ilham alıyor.
Teknik bilgisi olmayan kullanıcılar da `brew install` ile kurup kullanabilmeli.

## Stack
- Go (en güncel kararlı sürüm)
- cobra: komutlar
- Bubble Tea, Bubbles, Lip Gloss: TUI
- GoReleaser: dağıtım (Homebrew tap, Scoop, GitHub releases)

## Mimari
- main.go: sadece cmd.Execute() çağırır
- cmd/: cobra komutları
- internal/core/: dosya işlemleri, platform farkları. TUI'ye bağımlı OLMAMALI.
- internal/tui/: Bubble Tea modelleri ve görünümler

## Kurallar
- Dosyaları asla doğrudan silme; çöp kutusuna taşı ve onay iste.
- Platforma özel kodu internal/core içinde soyutla (önce macOS + Linux).
- Her yeni core fonksiyonu için geçici dizin kullanan test yaz.
- Ben Go'yu öğreniyorum: Go'ya özgü kalıpları kullandığında kısaca açıkla.
- Küçük adımlarla ilerle, her adımdan sonra `go build ./...` ile doğrula.
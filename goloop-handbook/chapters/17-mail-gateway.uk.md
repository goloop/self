[« Каталог, який ведуть руками](16-yaml-catalog.uk.md) · [Зміст](../main.uk.md)

---

# 17. Приймання пошти з перевіркою відправника

**Задача.** Сервіс приймає листи: відповіді на звернення до підтримки, документи на
адресу імпорту або пошту власних користувачів. У полі From можна написати будь-яку
адресу, тому відправника треба перевірити до того, як довіряти листу. А прийнятий
лист не можна втратити.

**Модулі.** [`smtp`](https://github.com/goloop/smtp) відповідає за протокол,
[`mailauth`](https://github.com/goloop/mailauth) перевіряє SPF, DKIM і DMARC,
[`message`](https://github.com/goloop/message) розбирає лист, а
[`mail`](https://github.com/goloop/mail) складає вихідний.

**Рецепт.** [`recipes/017-mail-gateway`](../recipes/017-mail-gateway/)

## Відхиляйте невідомих адресатів одразу

Сервер запитує про кожного адресата ще до читання листа:

```go
Recipient: func(_ context.Context, _ smtp.Envelope, to string) error {
	if !g.Local(to) {
		return smtp.Reject(550, "5.1.1", "No such mailbox")
	}
	return nil
},
```

Приймайте лише адреси, які обслуговуєте. Сервер, що приймає все, стає
пересильником чужого спаму.

## Перевіряйте отримані байти

SPF дивиться на IP-адресу з’єднання, DKIM - на підпис листа, а DMARC пов’язує обидва
результати з доменом у полі From:

```go
spf := mailauth.SPF(ctx, g.DNS, peer.Addr().Unmap(), env.From, env.Hello)
dkim := mailauth.Verify(ctx, g.DNS, raw, time.Time{})
dmarc := mailauth.DMARC(ctx, g.DNS, author, false, spf.Result, dkim)
```

Перевіряйте початкові байти, до будь-яких змін у заголовках. Далі рецепт ухвалює
одне з трьох рішень:

- DNS не відповів: відмова 451, і відправник спробує пізніше.
- DMARC не пройдено, а домен просить `reject`: відмова 550.
- В інших випадках: лист приймається, а результат зберігається разом із ним.

Сама лише помилка SPF не є причиною для відмови. Пересланий лист надходить з іншого
сервера, але його підпис DKIM лишається чинним, тож DMARC проходить.

Тут `mailauth.DMARC` вважає домен автора наявним. Щоб враховувати політику для
неіснуючих піддоменів, використовуйте `mailauth.AssessDMARC` із запитом, який
розпізнає NXDOMAIN.

## Не довіряйте чужому висновку

Відправник може сам додати `Authentication-Results: dmarc=pass`. Видаліть це поле,
перш ніж додати власне:

```go
stored, err := m.Rewrite(nil, "Authentication-Results")
if err != nil {
	return err
}
stored = append([]byte(results), stored...)
```

## Повертайте nil лише після збереження

Відсутність помилки з `Data` означає для відправника, що лист тепер у вас, і свою
копію він видалить. Спершу збережіть лист. Якщо не вдалося, поверніть помилку:
сервер відповість 451, і лист лишиться в черзі відправника.

## Підписуйте вихідні листи

`mail` складає MIME-лист, а `Signer.Sign` повертає поле `DKIM-Signature` саме для
цих байтів. Поставте його спереду:

```go
raw, err := letter.Bytes()
if err != nil {
	return nil, err
}
field, err := s.Sign(raw) // лише поле DKIM-Signature
if err != nil {
	return nil, err
}
return append(field, raw...), nil
```

Збережіть результат і використовуйте його для повторних спроб. Кожен виклик `Bytes`
створює новий Message-ID, тож складений наново лист - це вже інший лист.

## Запуск

Програма доставляє підписаний лист, підроблений із тим самим From і лист на
скриньку, якої не існує:

```
stored for ada@example.com: "Привіт" from grace@example.org: The compiler works.
signed: 250 at commit
forged: 550 at commit
unknown mailbox: 550 at rcpt
```

## Перед production

- Задайте серверу `TLSConfig`, щоб він пропонував STARTTLS. Рецепт працює на
  локальному інтерфейсі без TLS.
- Замініть `zone` у пам’яті на `net.DefaultResolver`.
- За балансувальником TCP усі листи нібито надходять від нього, і SPF не проходить.
  Обгорніть listener пакетом [`proxyproto`](https://github.com/goloop/proxyproto),
  щоб відновити справжню адресу.
- Щоб доставляти пошту на інші домени, знаходьте їхні сервери через
  [`maildns`](https://github.com/goloop/maildns).

## Головне

- Адресата перевіряйте до листа, а відправника - до збереження.
- 451 - для власних збоїв, 550 - для остаточної відмови.
- Про домен у From свідчить DMARC, а не окремо SPF чи DKIM.
- Видаляйте чужі `Authentication-Results`, перш ніж додавати свої.
- Повертайте nil із `Data` лише тоді, коли лист збережено.

---

[« Каталог, який ведуть руками](16-yaml-catalog.uk.md) · [Зміст](../main.uk.md)

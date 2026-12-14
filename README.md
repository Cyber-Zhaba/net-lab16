# net-lab16 — децентрализованная система кошельков

Лабораторная работа № 16. Три кошелька на Go на разных VDS, фронтенд-клиент
и дашборд на чистом HTML/JS (без своего бэкенда), плюс программа-атака для
демонстрации намеренной уязвимости. Всё взаимодействие — по WebSocket.

Подробности в `Техническое задание.md`.

## Компоненты

| Каталог | Что это |
|---|---|
| `proto/` | формат сообщений протокола (общий для кошелька и атаки) |
| `wallet/` | кошелёк: WebSocket-сервер, обнаружение соседей, переводы, журнал |
| `webserver/` | раздаёт статику `web/` по HTTP (у фронтендов своего бэкенда нет) |
| `web/client.html` | клиент пользователя: вход и перевод |
| `web/dashboard.html` | дашборд: балансы, переводы, интенсивность, обнаружение накрутки |
| `attacker/` | эксплуатирует дыру: льёт в кошелёк «деньги из ниоткуда» |

## Аккаунты

У всех трёх кошельков пароль для входа клиента — `bibbob`.

| Счёт | Пользователь | Пароль | Сервер | Адрес кошелька |
|---|---|---|---|---|
| `eric` | eric | `bibbob` | net1.yss.su | 185.104.251.226:9016 |
| `iki`  | iki  | `bibbob` | net2.yss.su | 185.102.139.161:9016 |
| `DP`   | DP   | `bibbob` | net3.yss.su | 185.102.139.168:9016 |

Веб-сервер (клиент + дашборд): `http://net1.yss.su:8080/`.

> Пока net3 недоступен, DP временно поднят на net11.yss.su:9016 — тогда кошельки
> запускаются с явным `-peers`, см. ниже.

## Сборка

```
make build     # в bin/ (под текущую ОС)
make linux     # в bin/linux/ (linux/amd64, статический бинарник для VDS)
```

## Запуск на VDS

Список серверов захардкожен в `wallet/main.go` (`defaultPeers`), поэтому при
запуске без `-peers` кошелёк сам находит остальных. На каждом сервере:

```
# net1:
./wallet -account eric -user eric -password bibbob -amount 1000 -addr :9016
# net2:
./wallet -account iki  -user iki  -password bibbob -amount 1000 -addr :9016
# net3:
./wallet -account DP   -user DP   -password bibbob -amount 1000 -addr :9016
```

Веб-сервер — на одном из серверов (например net1):

```
./webserver -addr :8080 -dir web
```

Порты 9016 (и 8080 для веб-сервера) открыть в `ufw`.

Если один из серверов заменён временным (например DP на net11), все три
кошелька запускаются с явным списком адресов:

```
P=185.104.251.226:9016,185.102.139.161:9016,net11.yss.su:9016
./wallet -account eric -user eric -password bibbob -amount 1000 -addr :9016 -peers $P
./wallet -account iki  -user iki  -password bibbob -amount 1000 -addr :9016 -peers $P
./wallet -account DP   -user DP   -password bibbob -amount 1000 -addr :9016 -peers $P
```

## Запуск локально (три кошелька на одной машине)

```
P=127.0.0.1:9001,127.0.0.1:9002,127.0.0.1:9003
./bin/wallet -account eric -user eric -password bibbob -amount 1000 -addr :9001 -peers $P
./bin/wallet -account iki  -user iki  -password bibbob -amount 1000 -addr :9002 -peers $P
./bin/wallet -account DP   -user DP   -password bibbob -amount 1000 -addr :9003 -peers $P
./bin/webserver -addr :8080 -dir web
```

Клиент — `http://127.0.0.1:8080/client.html`: ввести адрес кошелька
(`127.0.0.1:9001`) и пароль `bibbob`.
Дашборд — `http://127.0.0.1:8080/dashboard.html`: в поле адресов вписать три
`host:port`.

## Демонстрация уязвимости

```
./bin/attacker -target 185.102.139.161:9016 -to iki -sum 500 -interval 2s
```

Кошелёк принимает `credit` без проверки отправителя, поэтому баланс счёта `iki`
растёт «из ниоткуда». Это видно в клиенте и на дашборде: суммарные деньги в
системе превышают стартовые, строки от `hacker` подсвечены. Дыра намеренная;
её закрытие — отдельная задача и в этой версии не делается.

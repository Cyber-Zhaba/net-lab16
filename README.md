# net-lab16 — децентрализованная система кошельков

| Счёт | Пользователь | Пароль | Сервер | Адрес кошелька |
|---|---|---|---|---|
| `eric` | eric | `bibbob` | net1.yss.su | 185.104.251.226:9016 |
| `iki`  | iki  | `bibbob` | net2.yss.su | 185.102.139.161:9016 |
| `DP`   | DP   | `bibbob` | net11.yss.su | 45.9.75.158:9016 |

Веб-сервер (клиент + дашборд): `http://net1.yss.su:8080/`.

## Перезапуск процессов

Бинарники лежат в `/root/lab16`, запускаются через `setsid nohup` (переживают
выход из ssh), лог — в `wallet.log` / `web.log`. Перед стартом старый экземпляр
снимается по порту через `fuser -k`. Пока DP на net11, кошельки идут с явным
списком пиров:

```
P=185.104.251.226:9016,185.102.139.161:9016,net11.yss.su:9016
```

**eric (net1):**
```
ssh root@net1.yss.su
cd /root/lab16; fuser -k 9016/tcp; setsid nohup ./wallet -account eric -user eric -password bibbob -amount 1000 -addr :9016 -peers $P >wallet.log 2>&1 &
```

**iki (net2):**
```
ssh root@net2.yss.su
cd /root/lab16; fuser -k 9016/tcp; setsid nohup ./wallet -account iki -user iki -password bibbob -amount 1000 -addr :9016 -peers $P >wallet.log 2>&1 &
```

**DP (net11):**
```
ssh root@net11.yss.su
cd /root/lab16; fuser -k 9016/tcp; setsid nohup ./wallet -account DP -user DP -password bibbob -amount 1000 -addr :9016 -peers $P >wallet.log 2>&1 &
```

**веб-сервер (net1):**
```
ssh root@net1.yss.su
cd /root/lab16; fuser -k 8080/tcp; setsid nohup ./webserver -addr :8080 -dir web >web.log 2>&1 &
```

## Атака (демонстрация уязвимости)

Раз в `interval` шлёт кошельку `credit` и накручивает указанный счёт:

```
./attacker -target <адрес кошелька host:port> -to <счёт> -sum 500 -interval 2s
```

Например, накрутить `iki` на net2:

```
./attacker -target 185.102.139.161:9016 -to iki -sum 500 -interval 2s
```

Баланс счёта растёт «из ниоткуда» — видно в клиенте и на дашборде (строки от
`hacker` подсвечены, суммарные деньги превышают стартовые).

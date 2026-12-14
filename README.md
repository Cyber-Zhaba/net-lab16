# net-lab16

| Кошелёк | Сервер | IP |
|---|---|---|
| `eric` | net1.yss.su | 185.104.251.226 |
| `iki` | net2.yss.su | 185.102.139.161 |
| `DP` | net11.yss.su | 45.9.75.158 |

Перезапуск кошельков:

```
ssh root@net1.yss.su "tmux kill-session -t wallet 2>/dev/null; cd /root/lab16 && tmux new -d -s wallet './wallet -account eric -user eric -password bibbob -amount 1000 -addr :9016 -peers 185.104.251.226:9016,185.102.139.161:9016,net11.yss.su:9016'"
ssh root@net2.yss.su "tmux kill-session -t wallet 2>/dev/null; cd /root/lab16 && tmux new -d -s wallet './wallet -account iki -user iki -password bibbob -amount 1000 -addr :9016 -peers 185.104.251.226:9016,185.102.139.161:9016,net11.yss.su:9016'"
ssh root@net11.yss.su "tmux kill-session -t wallet 2>/dev/null; cd /root/lab16 && tmux new -d -s wallet './wallet -account DP -user DP -password bibbob -amount 1000 -addr :9016 -peers 185.104.251.226:9016,185.102.139.161:9016,net11.yss.su:9016'"
```

Перезапуск веб-сервера:

```
ssh root@net1.yss.su "tmux kill-session -t web 2>/dev/null; cd /root/lab16 && tmux new -d -s web './webserver -addr :8080 -dir web'"
```

Логи:

```
ssh -t root@net1.yss.su tmux attach -t wallet
```

## Атакер (флуд DP по 200 каждые 2 с)

Сборка под VDS:

```
make linux
scp bin/linux/attacker root@net11.yss.su:/root/lab16/attacker
```

Запуск (накручивает DP):

```
ssh root@net11.yss.su "cd /root/lab16 && tmux new -d -s attacker './attacker -target 45.9.75.158:9016 -to DP -sum 200 -interval 2s'"
```

Остановка:

```
ssh root@net11.yss.su "tmux kill-session -t attacker"
```

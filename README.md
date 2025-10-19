ansible-playbook playbooks/updateSoft.yaml -i inventory/hosts.yaml

ansible-playbook playbooks/updateNTP.yaml -i inventory/hosts.yaml  -e "NTP=ntp.example.com \
    FallbackNTP='0.debian.pool.ntp.org 1.debian.pool.ntp.org 2.debian.pool.ntp.org 3.debian.pool.ntp.org' \
    RootDistanceMaxSec=5 \
    PollIntervalMinSec=32 \
    PollIntervalMaxSec=2048 \
    ConnectionRetrySec=30 \
    SaveIntervalSec=30"
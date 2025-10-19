# Informations
Ce dépôt contient un Proof of Concept (POC) permettant de configurer et synchroniser plusieurs machines virtuelles via un backend en Golang, un frontend en VueJS et l’orchestration avec Ansible.

Le backend (si lancé en local) doit être lancé sous linux ou WSL. L'hôte doit avoir golang et nodejs ainsi qu'ansible.

**Logins des VM** 

Une fois les machines virtuelles lancées il faut s'assurer que les IPs sont les même que celles inscrites ici.
Pour ça tapez `ip a` sur chacune des machines virtuelles.

Ensuite vous pourrez modifier : 
1. `./frontend/src/data/ip.ts` -> entrez vos IP
2. `./backend/inventory/hosts.yaml` -> modifiez uniquement les IPS

### Une fois les IPs modifiées
Il va falloir renvoyer le binaire et le frontend sur les machines virtuelles (avec les nouvelles IPs) : 
Lancer `ansible-playbook playbooks/updateSoft.yaml -i inventory/hosts.yaml` depuis `./backend`

### Pour accéder aux VM
Le port de l'application est 8080, le backend fourni à la fois le frontend et le backend.

On se connecte via le navigateur avec : `http://192.168.1.22:8080/`

### En lancement local
1. Lancement du frontend (à exécuter dans le dossier frontend) : `npm install`, `npm run dev`, vous aurez un port pour le frontend
2. Lancement du backend (à exécuter dans le dossier backend sous WSL ou Linux) : `go mod tidy`, `go run main.go`

Le frontend fourni par le port 8080 (le backend) ne sera pas le bon, il faut aller sur celui fourni par le frontend.

### Erreur Ansible concernant le Host-Checking
Il faut utiliser ssh pour se connecter à chaque VM et accepter le texte : 
```
The authenticity of host '111.222.333.444 (111.222.333.444)' can't be established.
RSA key fingerprint is f3:cf:58:ae:71:0b:c8:04:6f:34:a3:b2:e4:1e:0c:8b.
Are you sure you want to continue connecting (yes/no)? 
```

Une fois entré yes Ansible marchera. Si les IP n'ont pas changé ça ne posera pas de problème mais il est probable que vous ayez à le faire.

##### Développement local 
1. Depuis wsl se connecter en ssh à toutes les machines et accepter le message vu au dessus

##### Fonctionnement sur les VM
1. SSH sur une VM
   1. SSH depuis cette même VM l'autre VM et la VM en elle même
    Exemple : 
    ```
    PS C:\Users\arthu> ssh root@192.168.1.22
    root@192.168.1.22's password:
    root@vmpoc2:~# ssh root@192.168.1.21

    DEMANDE HOST CHECKING -> écrire yes

    root@192.168.1.21's password:
    root@vmpoc1:~# exit
    root@vmpoc2:~# ssh root@192.168.1.22
    
    DEMANDE HOST CHECKING -> écrire yes

    root@192.168.1.22's password:
    root@vmpoc2:~# exit
    ```


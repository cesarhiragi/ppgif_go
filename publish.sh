app="Sagu"
host="147.93.13.178"
port="8888"
user="root"
password="Y@_Sd\$\$\$rQ888"
path="/home/app/sagu"
binario="sagu"
service_name="sagu"

# Script
config="env.toml"
service="/etc/systemd/system/$service_name.service"
service_src="[Unit]
Description=$app
After=postgresql.service
Requires=postgresql.service

[Service]
ExecStart=$path/$binario
WorkingDirectory=$path
Restart=always

[Install]
WantedBy=multi-user.target"

echo "Compilando.."
go build -o ./$binario main.go

echo "Verificando se o arquivo de configuração existe."
sshpass -p $password ssh -p $port $user@$host "[ -f $path/$config ]"
if [ $? -eq 0 ]; then
  echo "Arquivo de configuração encontrado."

  echo "Enviando o novo binário para nome temporário."
  sshpass -p $password scp -P $port $binario $user@$host:$path/$binario.new

  echo "Ajustando permissões no servidor."
  sshpass -p $password ssh -p $port $user@$host "chmod +x $path/$binario.new"

  echo "Substituindo binário de forma atômica."
  sshpass -p $password ssh -p $port $user@$host "mv $path/$binario.new $path/$binario"

  echo "Reiniciando o serviço."
  sshpass -p $password ssh -p $port $user@$host "systemctl restart $service_name"
else
  echo "Enviando o novo binário."
  sshpass -p $password scp -P $port $binario $user@$host:$path

  echo "Enviando o arquivo de configuração."
  sshpass -p $password scp -P $port $config $user@$host:$path   

  echo "Criando o serviço."
  sshpass -p $password ssh -p $port $user@$host "cat > $service << 'EOF'
$service_src
EOF"

  echo "Habilitando o serviço para iniciar automaticamente"
  sshpass -p $password ssh -p $port $user@$host "systemctl enable $service_name.service"

  echo "Reiniciando o servidor."
  sshpass -p $password ssh -p $port $user@$host "reboot"
fi

echo "Sistema publicado!"

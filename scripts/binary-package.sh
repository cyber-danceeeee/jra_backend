#!/bin/bash

serviceName="jra"

mkdir -p ${serviceName}-binary

cp -f deployments/binary/run.sh ${serviceName}-binary
chmod +x ${serviceName}-binary/run.sh

cp -f deployments/binary/deploy.sh ${serviceName}-binary
chmod +x ${serviceName}-binary/deploy.sh

cp -f cmd/${serviceName}/${serviceName} ${serviceName}-binary

# compressing binary file
#upx -9 ${serviceName}

tar zcvf ${serviceName}-binary.tar.gz ${serviceName}-binary
rm -rf ${serviceName}-binary

echo ""
echo "package binary successfully, output file = ${serviceName}-binary.tar.gz"

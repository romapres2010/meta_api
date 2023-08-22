../ab.exe -T application/json -l -k -c 1 -n 100000 "http://127.0.0.1:3000/app/system/entities/AssetClass/3113ad70-7114-1112-59a3-937ddd036b6d/json?[use_cache]=true" > ab_get_assetclass_0001.txt
../ab.exe -T application/json -l -k -c 2 -n 100000 "http://127.0.0.1:3000/app/system/entities/AssetClass/3113ad70-7114-1112-59a3-937ddd036b6d/json?[use_cache]=true" > ab_get_assetclass_0002.txt
../ab.exe -T application/json -l -k -c 4 -n 100000 "http://127.0.0.1:3000/app/system/entities/AssetClass/3113ad70-7114-1112-59a3-937ddd036b6d/json?[use_cache]=true" > ab_get_assetclass_0004.txt
../ab.exe -T application/json -l -k -c 8 -n 100000 "http://127.0.0.1:3000/app/system/entities/AssetClass/3113ad70-7114-1112-59a3-937ddd036b6d/json?[use_cache]=true" > ab_get_assetclass_0008.txt
../ab.exe -T application/json -l -k -c 16 -n 100000 "http://127.0.0.1:3000/app/system/entities/AssetClass/3113ad70-7114-1112-59a3-937ddd036b6d/json?[use_cache]=true" > ab_get_assetclass_0016.txt
../ab.exe -T application/json -l -k -c 256 -n 100000 "http://127.0.0.1:3000/app/system/entities/AssetClass/3113ad70-7114-1112-59a3-937ddd036b6d/json?[use_cache]=true" > ab_get_assetclass_0256.txt

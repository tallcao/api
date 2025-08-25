-- insert into device_categories(uuid,name,code) values('72e371e3-5e4b-4ea8-a832-36983ffc3cef','Device','device');


insert into locations(name,is_default) values('default',true);

insert into users(username,password) values('admin','$2a$10$6obzN2tO3w20SvOB.pzaWOE307/CDS0p06WIWqznUvrcKA0f8sFT.');

insert into vendors(uuid,name,code) values('b8646251-8157-46de-a7a8-78297c567bc9','ZTNET','ztnet');


insert into vendors(uuid,name,code) values('977c9fa1-14ea-4549-8dcc-1badad0288d6','Tuya','tuya');
insert into vendors(uuid,name,code) values('4cb92608-f743-46a2-a381-d56f84cc68a4','Linkoze','linkoze');
insert into vendors(uuid,name,code) values('d6d6d77f-8da7-4489-bf85-bb5c6f5a0676','Nous','nous');
insert into vendors(uuid,name,code) values('299ab636-a74a-4e54-bfa3-90e8c2dae9f3','easyiot','easyiot');

insert into device_categories(uuid,name,code) values('9133be02-0cb3-4704-bab3-e414daee48b1','控制器','controller');
insert into device_categories(uuid,name,code) values('71509bf5-21cf-4c14-b0ba-0b6026a8456f','子线路','line');

insert into device_categories(uuid,name,code) values('e43f3bd3-473a-4c87-b227-ae96cd4b4a6f','传感器','sensor');
insert into device_categories(uuid,name,code) values('e9522a0c-fcce-4922-9435-0236b3892abf','断路器','breaker');
insert into device_categories(uuid,name,code) values('9a74b2c6-20e8-47ef-8245-1ecfc2aec0a5','执行阀','valve');
insert into device_categories(uuid,name,code) values('8863617e-e9df-4823-a6c6-fc2ec4a77cfd','照明','light');
insert into device_categories(uuid,name,code) values('05b9c28e-28d0-4639-809e-68d92f4ff33b','电机','motor');


insert into device_models(vendor_uuid,category_uuid,name,model) values('977c9fa1-14ea-4549-8dcc-1badad0288d6','9133be02-0cb3-4704-bab3-e414daee48b1','TS0044','TS0044');
insert into device_models(vendor_uuid,category_uuid,name,model) values('977c9fa1-14ea-4549-8dcc-1badad0288d6','9133be02-0cb3-4704-bab3-e414daee48b1','ZG-101Z/D','ZG-101Z/D');
insert into device_models(vendor_uuid,category_uuid,name,model) values('977c9fa1-14ea-4549-8dcc-1badad0288d6','8863617e-e9df-4823-a6c6-fc2ec4a77cfd','TS0004','TS0004');
insert into device_models(vendor_uuid,category_uuid,name,model) values('977c9fa1-14ea-4549-8dcc-1badad0288d6','8863617e-e9df-4823-a6c6-fc2ec4a77cfd','TS0001','TS0001');
insert into device_models(vendor_uuid,category_uuid,name,model) values('977c9fa1-14ea-4549-8dcc-1badad0288d6','8863617e-e9df-4823-a6c6-fc2ec4a77cfd','TS0601_dimmer_2','TS0601_dimmer_2');



insert into device_models(vendor_uuid,category_uuid,name,model) values('299ab636-a74a-4e54-bfa3-90e8c2dae9f3','8863617e-e9df-4823-a6c6-fc2ec4a77cfd','ZB-IR01','ZB-IR01');

insert into device_models(vendor_uuid,category_uuid,name,model) values('4cb92608-f743-46a2-a381-d56f84cc68a4','9133be02-0cb3-4704-bab3-e414daee48b1','LKWSZ211','LKWSZ211');

insert into device_models(vendor_uuid,category_uuid,name,model) values('d6d6d77f-8da7-4489-bf85-bb5c6f5a0676','8863617e-e9df-4823-a6c6-fc2ec4a77cfd','L13Z','L13Z');

insert into device_models(vendor_uuid,category_uuid,name,model) values('b8646251-8157-46de-a7a8-78297c567bc9','71509bf5-21cf-4c14-b0ba-0b6026a8456f','line','line');
insert into device_models(vendor_uuid,category_uuid,name,model) values('b8646251-8157-46de-a7a8-78297c567bc9','9133be02-0cb3-4704-bab3-e414daee48b1','LORA无线面板','lora_panel');
insert into device_models(vendor_uuid,category_uuid,name,model) values('b8646251-8157-46de-a7a8-78297c567bc9','9133be02-0cb3-4704-bab3-e414daee48b1','串口面板','serial_panel');


insert into device_models(vendor_uuid,category_uuid,name,model,is_added) values('b8646251-8157-46de-a7a8-78297c567bc9','e43f3bd3-473a-4c87-b227-ae96cd4b4a6f','人体感应器','body',true);
insert into device_models(vendor_uuid,category_uuid,name,model,is_added) values('b8646251-8157-46de-a7a8-78297c567bc9','e43f3bd3-473a-4c87-b227-ae96cd4b4a6f','人体感应器 V4','body_v4',true);
insert into device_models(vendor_uuid,category_uuid,name,model,is_added) values('b8646251-8157-46de-a7a8-78297c567bc9','e9522a0c-fcce-4922-9435-0236b3892abf','STB3-125/R','stb3_125_r',true);
insert into device_models(vendor_uuid,category_uuid,name,model,is_added) values('b8646251-8157-46de-a7a8-78297c567bc9','e9522a0c-fcce-4922-9435-0236b3892abf','STB3-125/RJ','stb3_125_rj',true);
insert into device_models(vendor_uuid,category_uuid,name,model,is_added) values('b8646251-8157-46de-a7a8-78297c567bc9','9a74b2c6-20e8-47ef-8245-1ecfc2aec0a5','电磁阀','e_valve',true);
insert into device_models(vendor_uuid,category_uuid,name,model,is_added) values('b8646251-8157-46de-a7a8-78297c567bc9','8863617e-e9df-4823-a6c6-fc2ec4a77cfd','照明模块(4口) ZDM-4D/20A','light_module_4',true);
insert into device_models(vendor_uuid,category_uuid,name,model,is_added) values('b8646251-8157-46de-a7a8-78297c567bc9','8863617e-e9df-4823-a6c6-fc2ec4a77cfd','照明模块(8口) ZDM-8D/20A','light_module_8',true);
insert into device_models(vendor_uuid,category_uuid,name,model,is_added) values('b8646251-8157-46de-a7a8-78297c567bc9','8863617e-e9df-4823-a6c6-fc2ec4a77cfd','照明模块(16口) ZDM-16D/20A','light_module_16',true);
insert into device_models(vendor_uuid,category_uuid,name,model,is_added) values('b8646251-8157-46de-a7a8-78297c567bc9','8863617e-e9df-4823-a6c6-fc2ec4a77cfd','灯','light',true);
insert into device_models(vendor_uuid,category_uuid,name,model,is_added) values('b8646251-8157-46de-a7a8-78297c567bc9','e43f3bd3-473a-4c87-b227-ae96cd4b4a6f','土壤传感器','soil_sensor',true);
insert into device_models(vendor_uuid,category_uuid,name,model,is_added) values('b8646251-8157-46de-a7a8-78297c567bc9','e43f3bd3-473a-4c87-b227-ae96cd4b4a6f','雨水传感器 VMS-3000-YUX-N01 ','rain_sensor',true);
insert into device_models(vendor_uuid,category_uuid,name,model,is_added) values('b8646251-8157-46de-a7a8-78297c567bc9','05b9c28e-28d0-4639-809e-68d92f4ff33b','窗帘','motor_curtain',true);
insert into device_models(vendor_uuid,category_uuid,name,model,is_added) values('b8646251-8157-46de-a7a8-78297c567bc9','05b9c28e-28d0-4639-809e-68d92f4ff33b','卷帘','motor',true);
insert into device_models(vendor_uuid,category_uuid,name,model,is_added) values('b8646251-8157-46de-a7a8-78297c567bc9','05b9c28e-28d0-4639-809e-68d92f4ff33b','推窗器','motor_fr',true);
insert into device_models(vendor_uuid,category_uuid,name,model,is_added) values('b8646251-8157-46de-a7a8-78297c567bc9','8863617e-e9df-4823-a6c6-fc2ec4a77cfd','继电器控制板 R1016','r1016',true);


update device_models set properties='{"properties":[{"identifier":"body","name":"是否有人","dataType":{"type":"bool"},"accessMode":"r"}]}' where model='body' or model='body_v4';
update device_models set properties='{"properties":[{"identifier":"on","name":"开关状态","dataType":{"type":"bool"},"accessMode":"rw"},{"identifier":"lock","name":"锁定状态","dataType":{"type":"bool"},"accessMode":"r"}],"services":[{"identifier":"on","name":"开"},{"identifier":"off","name":"关"},{"identifier":"toggle","name":"切换"}]}' where model='stb3_125_r';
update device_models set properties='{"properties":[{"identifier":"on","name":"开关状态","dataType":{"type":"bool"},"accessMode":"rw"},{"identifier":"lock","name":"锁定状态","dataType":{"type":"bool"},"accessMode":"r"},{"identifier":"quantity","name":"电量","dataType":{"type":"float","unit":"度"},"accessMode":"r"}],"services":[{"identifier":"on","name":"开"},{"identifier":"off","name":"关"},{"identifier":"toggle","name":"切换"}]}' where model='stb3_125_rj';
update device_models set properties='{"properties":[{"identifier":"on","name":"开关状态","dataType":{"type":"bool"},"accessMode":"rw"}],"services":[{"identifier":"on","name":"开"},{"identifier":"off","name":"关"},{"identifier":"toggle","name":"切换"}]}' where model='e_valve';
update device_models set properties='{"properties":[{"identifier":"temperature","name":"温度","dataType":{"type":"float","unit":"℃"},"accessMode":"r"},{"identifier":"humidity","name":"湿度","dataType":{"type":"float","unit":"%"},"accessMode":"r"},{"identifier":"conductivity","name":"电导率","dataType":{"type":"float"},"accessMode":"r"},{"identifier":"ph","name":"PH值","dataType":{"type":"float"},"accessMode":"r"}]}' where model='soil_sensor';
update device_models set properties='{"properties":[{"identifier":"raining","name":"是否有雨","dataType":{"type":"bool"},"accessMode":"r"}]}' where model='rain_sensor';
update device_models set properties='{"properties":[{"identifier":"on","name":"开关状态","dataType":{"type":"bool"},"accessMode":"rw"}],"services":[{"identifier":"on","name":"开"},{"identifier":"off","name":"关"},{"identifier":"toggle","name":"切换"}]}' where model='light' or model='line';
update device_models set properties='{"properties":[{"identifier":"status","name":"开关状态","dataType":{"type":"array","array":{"type":"bool"}},"accessMode":"r"}],"services":[{"identifier":"fullOn","name":"全开"},{"identifier":"fullOff","name":"全关"}]}' where model='light_module_4' or model='light_module_8'or model='light_module_16'or model='r1016';
update device_models set properties='{"properties":[{"identifier":"percent","name":"打开百分比","dataType":{"type":"int","min":0,"max":100},"accessMode":"rw"}],"services":[{"identifier":"open","name":"开"},{"identifier":"close","name":"关"},{"identifier":"stop","name":"停"},{"identifier":"percent","name":"打开百分比","input":[{"identifier":"data","name":"百分比","dataType":{"type":"int","min":0,"max":100}}]}]}' where model='motor_curtain';
update device_models set properties='{"properties":[{"identifier":"percent","name":"打开百分比","dataType":{"type":"int","min":0,"max":100},"accessMode":"rw"}],"services":[{"identifier":"open","name":"开"},{"identifier":"close","name":"关"},{"identifier":"stop","name":"停"},{"identifier":"percent","name":"打开百分比","input":[{"identifier":"data","name":"百分比","dataType":{"type":"int","min":0,"max":100}}]},{"identifier":"setUp","name":"设置上限"},{"identifier":"setDown","name":"设置下限"}]}' where model='motor';
update device_models set properties='{"properties":[{"identifier":"status","name":"状态","dataType":{"type":"enum","enum":{"0":"停止","1":"打开","2":"关闭"}},"accessMode":"rw"}],"services":[{"identifier":"open","name":"开"},{"identifier":"close","name":"关"},{"identifier":"stop","name":"停"}]}' where model='motor_fr';
update device_models set properties='{"properties":[{"identifier":"action","name":"面板按键动作","dataType":{"type":"enum","enum":{"1":"按下按键1","2":"按下按键2","3":"按下按键3"}},"accessMode":"r"}]}' where model='lora_panel';

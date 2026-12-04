import importlib.util,sys,os,time,json,traceback
from pathlib import Path
spec=importlib.util.spec_from_file_location('detour',Path.cwd()/'tools/test-browser-detours-device.py');m=importlib.util.module_from_spec(spec);spec.loader.exec_module(m);m.r,m.u=m.load_helpers();u=m.u;u.OUT.mkdir(parents=True,exist_ok=False);u.trail=Path(u.sim('get_app_container',u.SIM,u.APP,'data'))/'Library/Application Support/exact'/u.APP/'data/read-trails.json';assert not u.trail.exists(); orig=m.size_token(m.settings_size()); scheme=u.sim('ui',u.SIM,'appearance').lower().strip();assert scheme in ('light','dark','unspecified')
def reach(label,id):
 for _ in range(7):
  if label in m.tree():return
  m.device('scroll','down','0.45','--settle')
 raise RuntimeError('unreachable '+id)
try:
 m.device('settings','text-size',m.MAX_SIZE);assert m.size_token(m.settings_size())==m.MAX_SIZE
 for mode in ['light','dark']:
  u.out=u.OUT/mode;u.out.mkdir();u.sim('ui',u.SIM,'appearance',mode);m.device('open',u.APP,'--foreground');m.wait(m.ADDRESS)
  try:
   m.checkpoint('toolbar',m.ADDRESS);m.geometry('toolbar',[(m.ADDRESS,'trail-address'),('Back','trail-back'),('Forward','trail-forward'),('Tabs, 1 open','trail-tabs')]);m.controls();reach('Inbox','browser-inbox');m.checkpoint('controls','Inbox');m.geometry('controls',[('Inbox','browser-inbox'),(m.IDENTITY,'browser-identity')]);m.tap('Inbox','browser-inbox');m.wait('No identity selected');m.checkpoint('inbox','Close Inbox');m.geometry('inbox',[('Close Inbox','inbox-close'),('Identity and settings','activity-open-me')]);m.tap('Close Inbox','inbox-close');m.wait(m.ADDRESS);m.controls();reach(m.IDENTITY,'browser-identity');m.checkpoint('identity-row',m.IDENTITY);m.geometry('identity-row',[(m.IDENTITY,'browser-identity')]);m.tap(m.IDENTITY,'browser-identity');m.identity_empty();m.checkpoint('identity','No identity yet');m.geometry('identity',[('Close Identity and settings','identity-close')]);m.close_identity();m.wait(m.ADDRESS);print('PASS',mode,flush=True)
  except Exception as e:print('FAIL',mode,str(e),flush=True)
  finally:m.device('close');u.sim('terminate',u.SIM,u.APP,check=False)
finally:
 u.sim('ui',u.SIM,'appearance',scheme);m.device('settings','text-size',orig);print('restored',scheme,m.size_token(m.settings_size()),flush=True)

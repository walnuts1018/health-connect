from pathlib import Path
import re
import sys
schemas=[]
fields=[]
methods=[]
for f in sorted(Path('store/models').glob('health.*.bob.go')):
    table=f.name.split('.')[1]
    if table in ('provider_accounts','person'):continue
    name=''.join(x.title() for x in table.split('_'))
    cols=[];sel=[];keys=[]
    for t,k in re.findall(r'\s+(\S+)\s+`db:"([^",]+)[^"]*" ',f.read_text().split('\n\tR ')[0].split('Slice is an alias')[0]):
        if k in ('oauth_client_id','legacy_client_id','fingerprint','mac_address','external_subject','legacy_user_id','health_user_id','raw_tcx','sha256'):continue
        if k in ('id','record_id','partial_data') or re.fullmatch('ord[0-9]+',k):keys.append('t."'+k+'"')
        scalar='Boolean' if 'bool' in t else 'Int' if 'int32' in t or 'int16' in t else 'String'
        cols.append(k+': '+scalar)
        sel.append('t."'+k+'"'+('::text' if scalar=='String' else '')+' AS "'+k+'"')
    assert keys and cols,table
    fields.append(table+'(limit: Int! = 100, offset: Int! = 0): ['+name+'!]!')
    schemas.append('type '+name+' {\n  '+'\n  '.join(cols)+'\n}')
    query='SELECT row_to_json(q) FROM (SELECT '+','.join(sel)+' FROM health.'+table.removesuffix('_model')+' t'
    if table!='origins':
        key='id' if table=='records' else 'record_id'
        query+=' JOIN ingest.records src ON src.id=t.'+key+' WHERE src.absent_since IS NULL'
    query+=' ORDER BY '+','.join(keys)+' LIMIT $1 OFFSET $2) q'
    methods.append((table,name,query))
Path('graph/schema.graphqls').write_text('type Query {\n  '+'\n  '.join(fields)+'\n}\n'+'\n'.join(schemas)+'\n')
if '--queries' in sys.argv:
    data=Path('graph/generated.go').read_text().split('type QueryResolver interface {')[1].split('}')[0]
    out=['package graph','import ("context";"github.com/walnuts1018/health-connect/graph/model")']
    for table,name,q in methods:
        method=re.search(r'(\w+)\(ctx context.Context, limit int, offset int\) \(\[\]\*model\.'+name+r', error\)',data,re.I)
        assert method,name
        name=method[0].split('model.')[1].split(',')[0]
        out.append('func(r *Resolver) '+method[0]+' { return fetch[model.'+name+'](ctx,r.DB,`'+q+'`,limit,offset) }')
    Path('graph/queries.go').write_text('\n'.join(out))

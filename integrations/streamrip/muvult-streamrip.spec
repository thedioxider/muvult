# -*- mode: python ; coding: utf-8 -*-

a = Analysis(["main.py"])

pyz = PYZ(a.pure)

exe = EXE(
    pyz,
    a.scripts,
    a.binaries,
    a.datas,
    [],
    name="muvult-streamrip",
    debug=False,
    console=True,
)

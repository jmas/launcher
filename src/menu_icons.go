package main

import (
	"encoding/json"
	"strings"

	rl "github.com/gen2brain/raylib-go/raylib"
)

type iconReadyMsg struct {
	gen      uint64
	src      string // iconLoadKey (image URL/path + aspect)
	data     []byte
	descKey  string
	imgSrc   string
	aspect   IconAspect
	bakeBase int32
}

func descriptorIconFromRaw(descriptorSource string, raw []byte) string {
	var peek struct {
		Icon string `json:"icon"`
	}
	if err := json.Unmarshal(raw, &peek); err != nil {
		return ""
	}
	icon := strings.TrimSpace(peek.Icon)
	if icon == "" {
		return ""
	}
	return resolveImageSource(descriptorSource, icon)
}

func appendUniqueInt(slots []int, slot int) []int {
	for _, s := range slots {
		if s == slot {
			return slots
		}
	}
	return append(slots, slot)
}

func (m *menuIcons) resetIconLoads() {
	m.slotsBySrc = make(map[string][]int)
	m.slotsByDesc = make(map[string][]int)
	m.loading = make(map[string]struct{})
	m.loadedData = make(map[string][]byte)
}

func (m *menuIcons) ensureItemAspects(n int) {
	if len(m.itemAspects) != n {
		m.itemAspects = make([]IconAspect, n)
	}
}

func (m *menuIcons) ItemAspect(slot int) IconAspect {
	if slot >= 0 && slot < len(m.itemAspects) {
		return m.itemAspects[slot]
	}
	return IconAspectSquare()
}

func (m *menuIcons) enqueueIconLoad(imageSrc string, slot int, aspect IconAspect, bakeBase int32) {
	imageSrc = strings.TrimSpace(imageSrc)
	if imageSrc == "" {
		return
	}
	key := iconLoadKey(imageSrc, aspect)
	m.slotsBySrc[key] = appendUniqueInt(m.slotsBySrc[key], slot)
	if data, ok := m.loadedData[key]; ok {
		m.applyIconToSlots(key, data, []int{slot})
		return
	}
	if _, ok := m.loading[key]; ok {
		return
	}
	m.loading[key] = struct{}{}
	gen := m.gen
	ch := m.readyCh
	go func() {
		data, ok := loadPreparedIconBytes(imageSrc, bakeBase, aspect)
		if !ok {
			data = nil
		}
		select {
		case ch <- iconReadyMsg{gen: gen, src: key, data: data}:
		default:
		}
	}()
}

func (m *menuIcons) queueIconRef(resolveBase, ref string, slot int, aspect IconAspect, bakeBase int32) {
	ref = strings.TrimSpace(ref)
	if ref == "" {
		return
	}
	m.enqueueIconLoad(resolveImageSource(resolveBase, ref), slot, aspect, bakeBase)
}

func (m *menuIcons) queueMenuItemIcon(menu *menuConfig, menuSource string, it menuItem, slot int, aspect IconAspect, bakeBase int32) {
	if ref := strings.TrimSpace(it.Icon); ref != "" {
		m.queueIconRef(menuSource, ref, slot, aspect, bakeBase)
		return
	}
	m.queueDescriptorIcon(menuSource, it.URL, slot, aspect, bakeBase)
}

func (m *menuIcons) queueDescriptorIcon(menuSource, itemURL string, slot int, aspect IconAspect, bakeBase int32) {
	descSrc := resolveMenuSource(menuSource, strings.TrimSpace(itemURL))
	if descSrc == "" {
		return
	}
	descKey := "desc|" + descSrc
	m.slotsByDesc[descKey] = appendUniqueInt(m.slotsByDesc[descKey], slot)
	if _, ok := m.loading[descKey]; ok {
		return
	}
	m.loading[descKey] = struct{}{}
	gen := m.gen
	ch := m.readyCh
	go func() {
		imgSrc := ""
		raw, err := readMenuBytes(descSrc)
		if err == nil {
			if kind, kerr := menuDocumentKind(raw); kerr == nil && kind != documentTypeMenu {
				imgSrc = descriptorIconFromRaw(descSrc, raw)
			}
		}
		select {
		case ch <- iconReadyMsg{gen: gen, descKey: descKey, imgSrc: imgSrc, aspect: aspect, bakeBase: bakeBase}:
		default:
		}
	}()
}

func (m *menuIcons) applyIconToSlots(src string, data []byte, slots []int) {
	if len(data) == 0 {
		return
	}
	for _, slot := range slots {
		tex, ok := textureFromImageBytes(src, data, false, 0)
		if !ok {
			continue
		}
		if slot == iconSlotTitle {
			if m.TitleOK {
				rl.UnloadTexture(m.Title)
			}
			m.Title = tex
			m.TitleOK = true
			continue
		}
		if slot < 0 || slot >= len(m.Items) {
			rl.UnloadTexture(tex)
			continue
		}
		if m.ItemsOK[slot] {
			rl.UnloadTexture(m.Items[slot])
		}
		m.Items[slot] = tex
		m.ItemsOK[slot] = true
	}
}

func (m *menuIcons) handleIconReady(msg iconReadyMsg) {
	if msg.descKey != "" {
		delete(m.loading, msg.descKey)
		slots := m.slotsByDesc[msg.descKey]
		delete(m.slotsByDesc, msg.descKey)
		imgSrc := strings.TrimSpace(msg.imgSrc)
		if imgSrc == "" || len(slots) == 0 {
			return
		}
		for _, slot := range slots {
			m.enqueueIconLoad(imgSrc, slot, msg.aspect, msg.bakeBase)
		}
		return
	}
	src := strings.TrimSpace(msg.src)
	if src == "" {
		return
	}
	delete(m.loading, src)
	slots := m.slotsBySrc[src]
	if len(slots) == 0 {
		return
	}
	if len(msg.data) == 0 {
		return
	}
	m.loadedData[src] = msg.data
	m.applyIconToSlots(src, msg.data, slots)
}

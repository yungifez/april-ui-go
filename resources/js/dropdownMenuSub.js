export default () => ({
    subOpen: false,
    subPreview: false,
    previewTimer: null,
    root: {
        ['@mouseenter']() {
            clearTimeout(this.previewTimer);
        },
        [':data-state']() {
            return this.subOpen ? 'open' : 'closed';
        },
        ['@keydown.escape']() {
            return this.closeSub();
        },
        ['@click.outside']() {
            return this.closeSub();
        },
        ['@keydown.right']() {
            return this.open();
        },
        [':aria-expanded']() {
            return this.subOpen;
        },
        ['@mouseleave']() {
            this.closePreview();
        },
    },
    trigger: {
        [':data-state']() {
            return this.subOpen ? 'open' : 'closed';
        },
        ['@click.capture.stop']() {
            return this.open();
        },
        ['@mouseenter']() {
            this.openPreview();
            this.$focus.focus(this.$el);
        },
        ['@focus']() {
            this.$el.setAttribute('tabindex', 0)
        },
        ['@focusout']() {
            this.$el.setAttribute('tabindex', -1)
        },
    },
    template: {
        ['x-if']() {
            return this.subOpen || this.subPreview;
        },
    },
    content: {
        [':data-state']() {
            return this.subOpen ? 'open' : 'closed';
        },
        ['x-anchor.right-start.no-style']() {
            return this.$refs.subTrigger;
        },
        [':style']() {
            let correction = 0
            if (this.$anchor.x + this.$refs.subContent.scrollWidth > window.innerWidth) {
                correction = this.$refs.subContent.getBoundingClientRect().width / 2
            }
            else if (this.$anchor.x - this.$refs.subTrigger.getBoundingClientRect().width <= 0) {
                correction = -this.$refs.subContent.getBoundingClientRect().width
            }
            return { position: 'absolute', top: this.$anchor.y + 'px', left: this.$anchor.x - correction + 'px' };
        },
        ['x-trap']() {
            return this.subOpen;
        },
        ['x-show']() {
            return this.subOpen || this.subPreview;
        },
        ['x-transition']() {
            return true;
        },
        ['x-cloak']() {
            return true;
        },
        ['@keydown.down.prevent']() {
            return this.$focus.wrap().next();
        },
        ['@keydown.up.prevent']() {
            return this.$focus.wrap().previous();
        },
        ['@keydown']($event) {
            if ($event.key == 'Home') {
                return this.$focus.wrap().first();
            }
            if ($event.key == 'End') {
                return this.$focus.wrap().last();
            }
        },
        ['@keydown.left.stop']() {
            return this.closeSub();
        },
    },
    menuItem: {
        ['@click']() {
            this.closeSub();
            this.$data.closeDropdownMenu()
        },
        ['@mouseover']() {
            return this.$focus.focus(this.$el);
        },
        [':tabindex']() {
            (this.subOpen || this.subPreview) && this.$el.isEqualNode(this.$root.querySelectorAll('button')[2]) ? 0 : -1
        },
        ['@focus']() {
            this.$el.setAttribute('tabindex', 0)
        },
        ['@focusout']() {
            this.$el.setAttribute('tabindex', -1)
        },
        ['@keydown.tab']() {
            this.closeSub()
        },
    },
    open() {
        this.subOpen = true
    },
    closeSub() {
        this.subOpen = false;
        this.subPreview = false;
        clearTimeout(this.previewTimer);
    },
    toggle() {
        this.subOpen == true ? this.closeSub() : this.open()
    },
    openPreview() {
        if (window.innerWidth <= 640) {  // no previews on mobile boohoo
            return
        }
        clearTimeout(this.previewTimer);
        this.subPreview = true;
    },
    closePreview() {
        clearTimeout(this.previewTimer);
        this.previewTimer = setTimeout(() => { this.subPreview = false; }, 150);
    },
    destroy() {
        clearTimeout(this.previewTimer);
    }
})

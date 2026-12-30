// Adapted from mjml-accordion, mjml-navbar and mjml-social 5.4.1 (MIT).

package mjml

const accordionCSS = `
      noinput.mj-accordion-checkbox { display:block!important; }

      @media yahoo, only screen and (min-width:0) {
        .mj-accordion-element { display:block; }
        .mj-accordion-checkbox[type="checkbox"], .mj-accordion-less { display:none!important; }
        .mj-accordion-checkbox[type="checkbox"] + * .mj-accordion-title { cursor:pointer; touch-action:manipulation; -webkit-user-select:none; -moz-user-select:none; user-select:none; }
        .mj-accordion-checkbox[type="checkbox"] + * .mj-accordion-content { overflow:hidden; display:none; }
        .mj-accordion-checkbox[type="checkbox"] + * .mj-accordion-more { display:block!important; }
        .mj-accordion-checkbox:checked + * .mj-accordion-content { display:block; }
        .mj-accordion-checkbox:checked + * .mj-accordion-more { display:none!important; }
        .mj-accordion-checkbox:checked + * .mj-accordion-less { display:block!important; }
      }

      .moz-text-html input.mj-accordion-checkbox + * .mj-accordion-title { cursor: auto; touch-action: auto; -webkit-user-select: auto; -moz-user-select: auto; user-select: auto; }
      .moz-text-html input.mj-accordion-checkbox + * .mj-accordion-content { overflow: hidden; display: block; }
      .moz-text-html input.mj-accordion-checkbox + * .mj-accordion-ico { display: none; }

      @goodbye { @gmail }
    `
const navbarCSS = `
      noinput.mj-menu-checkbox { display:block!important; max-height:none!important; visibility:visible!important; }

      @media only screen and (max-width:{{breakpoint}}) {
        .mj-menu-checkbox[type="checkbox"] ~ .mj-inline-links { display:none!important; }
        .mj-menu-checkbox[type="checkbox"]:checked ~ .mj-inline-links,
        .mj-menu-checkbox[type="checkbox"] ~ .mj-menu-trigger { display:block!important; max-width:none!important; max-height:none!important; font-size:inherit!important; }
        .mj-menu-checkbox[type="checkbox"] ~ .mj-inline-links > a { display:block!important; }
        .mj-menu-checkbox[type="checkbox"]:checked ~ .mj-menu-trigger .mj-menu-icon-close { display:block!important; }
        .mj-menu-checkbox[type="checkbox"]:checked ~ .mj-menu-trigger .mj-menu-icon-open { display:none!important; }
      }
    `

var networks = map[string]Attributes{
	"facebook":   {"share-url": "https://www.facebook.com/sharer/sharer.php?u=[[URL]]", "background-color": "#3b5998", "src": "https://www.mailjet.com/images/theme/v1/icons/ico-social/facebook.png"},
	"twitter":    {"share-url": "https://twitter.com/intent/tweet?url=[[URL]]", "background-color": "#55acee", "src": "https://www.mailjet.com/images/theme/v1/icons/ico-social/twitter.png"},
	"x":          {"share-url": "https://twitter.com/intent/tweet?url=[[URL]]", "background-color": "#000000", "src": "https://www.mailjet.com/images/theme/v1/icons/ico-social/twitter-x.png"},
	"google":     {"share-url": "https://plus.google.com/share?url=[[URL]]", "background-color": "#dc4e41", "src": "https://www.mailjet.com/images/theme/v1/icons/ico-social/google-plus.png"},
	"pinterest":  {"share-url": "https://pinterest.com/pin/create/button/?url=[[URL]]&media=&description=", "background-color": "#bd081c", "src": "https://www.mailjet.com/images/theme/v1/icons/ico-social/pinterest.png"},
	"linkedin":   {"share-url": "https://www.linkedin.com/shareArticle?mini=true&url=[[URL]]&title=&summary=&source=", "background-color": "#0077b5", "src": "https://www.mailjet.com/images/theme/v1/icons/ico-social/linkedin.png"},
	"instagram":  {"background-color": "#3f729b", "src": "https://www.mailjet.com/images/theme/v1/icons/ico-social/instagram.png"},
	"web":        {"background-color": "#4BADE9", "src": "https://www.mailjet.com/images/theme/v1/icons/ico-social/web.png"},
	"snapchat":   {"background-color": "#FFFA54", "src": "https://www.mailjet.com/images/theme/v1/icons/ico-social/snapchat.png"},
	"youtube":    {"background-color": "#EB3323", "src": "https://www.mailjet.com/images/theme/v1/icons/ico-social/youtube.png"},
	"tumblr":     {"share-url": "https://www.tumblr.com/widgets/share/tool?canonicalUrl=[[URL]]", "background-color": "#344356", "src": "https://www.mailjet.com/images/theme/v1/icons/ico-social/tumblr.png"},
	"github":     {"background-color": "#000000", "src": "https://www.mailjet.com/images/theme/v1/icons/ico-social/github.png"},
	"xing":       {"share-url": "https://www.xing.com/app/user?op=share&url=[[URL]]", "background-color": "#296366", "src": "https://www.mailjet.com/images/theme/v1/icons/ico-social/xing.png"},
	"vimeo":      {"background-color": "#53B4E7", "src": "https://www.mailjet.com/images/theme/v1/icons/ico-social/vimeo.png"},
	"medium":     {"background-color": "#000000", "src": "https://www.mailjet.com/images/theme/v1/icons/ico-social/medium.png"},
	"soundcloud": {"background-color": "#EF7F31", "src": "https://www.mailjet.com/images/theme/v1/icons/ico-social/soundcloud.png"},
	"dribbble":   {"background-color": "#D95988", "src": "https://www.mailjet.com/images/theme/v1/icons/ico-social/dribbble.png"},
}

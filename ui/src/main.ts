import ProductsView from "./views/ProductsView.vue";
import DevicesView from "./views/DevicesView.vue";



export default {
  components: {},
  routes: [
    {
      parentName: "Iot",
      route: {
        path: "/products",
        name: "products",
        component: ProductsView,
        meta: {
          title: "产品",
        },
      },
    },
    {
      parentName: "Iot",
      route: {
        path: "/devices",
        name: "devices",
        component: DevicesView,
        meta: {
          title: "设备",
        },
      },
    },
  ],
};
